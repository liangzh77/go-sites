package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func testStore(t *testing.T) *keyStore {
	t.Helper()
	store, err := openKeyStore(filepath.Join(t.TempDir(), "keys.db"), testCipher(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.close() })
	return store
}

func seedKey(t *testing.T, store *keyStore) (Provider, ModelConfig, APIKey) {
	t.Helper()
	enabled := true
	provider, err := store.createProvider(ProviderInput{
		Name: "Mock Provider", PresetID: "custom", Category: "测试",
		Protocol: protocolOpenAIChat, BaseURL: "https://api.example.com/v1",
		AuthMode: authBearer, Enabled: &enabled,
	})
	if err != nil {
		t.Fatal(err)
	}
	model, err := store.createModel(provider.ID, ModelInput{
		ModelID: "mock-model", DefaultTest: true, Source: "manual",
		TestParams: json.RawMessage(`{"temperature":0}`),
	})
	if err != nil {
		t.Fatal(err)
	}
	secret := "sk-test-super-secret-value"
	key, err := store.createAPIKey(provider.ID, APIKeyInput{
		Alias: "Primary", Secret: &secret, Enabled: &enabled,
		TestModel: model.ModelID, ReminderDays: 30,
		ExpiresOn: time.Now().AddDate(0, 1, 0).Format("2006-01-02"),
	})
	if err != nil {
		t.Fatal(err)
	}
	return provider, model, key
}

func TestStorePersistsEncryptedSecretsAndBackup(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "keys.db")
	cipher := testCipher(t)
	store, err := openKeyStore(path, cipher)
	if err != nil {
		t.Fatal(err)
	}
	provider, model, key := seedKey(t, store)
	if provider.ID == "" || model.ID == "" || key.ID == "" {
		t.Fatal("seed records have empty IDs")
	}

	var ciphertext string
	if err := store.db.QueryRow(`SELECT ciphertext FROM api_keys WHERE id = ?`, key.ID).Scan(&ciphertext); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(ciphertext, "sk-test-super-secret-value") || !strings.HasPrefix(ciphertext, "v1:") {
		t.Fatalf("stored ciphertext = %q", ciphertext)
	}
	providers, err := store.listProviders()
	if err != nil || len(providers) != 1 || len(providers[0].Keys) != 1 {
		t.Fatalf("listProviders = %+v, %v", providers, err)
	}
	if got := providers[0].Keys[0].MaskedKey; strings.Contains(got, "super-secret") {
		t.Fatalf("list response leaked secret: %q", got)
	}
	if secret, err := store.revealSecret(key.ID); err != nil || secret != "sk-test-super-secret-value" {
		t.Fatalf("revealSecret = %q, %v", secret, err)
	}

	backup := filepath.Join(root, "backup.db")
	if err := store.backup(backup); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Stat(backup); err != nil || info.Size() == 0 {
		t.Fatalf("backup stat = %v, %v", info, err)
	}
	restored, err := openKeyStore(backup, cipher)
	if err != nil {
		t.Fatal(err)
	}
	defer restored.close()
	if secret, err := restored.revealSecret(key.ID); err != nil || secret != "sk-test-super-secret-value" {
		t.Fatalf("secret from restored backup = %q, %v", secret, err)
	}
	if err := store.close(); err != nil {
		t.Fatal(err)
	}

	reopened, err := openKeyStore(path, cipher)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.close()
	if secret, err := reopened.revealSecret(key.ID); err != nil || secret != "sk-test-super-secret-value" {
		t.Fatalf("secret after restart = %q, %v", secret, err)
	}
}

func TestConfigurationChangeRejectsOlderDetectionResult(t *testing.T) {
	store := testStore(t)
	provider, model, key := seedKey(t, store)
	target := mustDetectionTarget(t, store, key.ID)

	updated, err := store.updateModel(model.ID, ModelInput{
		ModelID: model.ModelID, ContextWindow: int64Ptr(128000),
		DefaultTest: true, Source: "manual", TestParams: json.RawMessage(`{}`),
	})
	if err != nil {
		t.Fatal(err)
	}
	_ = provider
	_ = updated

	old := detectionFromTarget(target, statusSuccess)
	saved, err := store.saveDetection(old)
	if err != nil {
		t.Fatal(err)
	}
	if !saved.Stale {
		t.Fatal("old detection result was not marked stale")
	}
	current, err := store.apiKeyByID(key.ID)
	if err != nil {
		t.Fatal(err)
	}
	if current.Status != statusUntested || !current.StatusStale {
		t.Fatalf("configuration was overwritten: %+v", current)
	}

	newTarget := mustDetectionTarget(t, store, key.ID)
	fresh := detectionFromTarget(newTarget, statusSuccess)
	saved, err = store.saveDetection(fresh)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Stale {
		t.Fatal("fresh detection result was marked stale")
	}
	current, err = store.apiKeyByID(key.ID)
	if err != nil {
		t.Fatal(err)
	}
	if current.Status != statusSuccess || current.StatusStale {
		t.Fatalf("fresh status not applied: %+v", current)
	}
}

func TestDeleteModelRefusesAKeyReference(t *testing.T) {
	store := testStore(t)
	_, model, _ := seedKey(t, store)
	if err := store.deleteModel(model.ID); !errors.Is(err, errConflict) {
		t.Fatalf("deleteModel error = %v, want conflict", err)
	}
}

func TestExpiryDaysUsesShanghaiCivilDate(t *testing.T) {
	location := time.FixedZone("Asia/Shanghai", 8*60*60)
	tomorrow := time.Now().In(location).AddDate(0, 0, 1).Format("2006-01-02")
	days := expiryDays(tomorrow)
	if days == nil || *days != 1 {
		t.Fatalf("expiryDays(%s) = %v, want 1", tomorrow, days)
	}
}

func TestImportDiscoveredModelsEnrichesAndIsIdempotent(t *testing.T) {
	store := testStore(t)
	provider, existing, key := seedKey(t, store)
	thinking := true
	discovered := []DiscoveredModel{
		{
			ID: existing.ModelID, Name: "Mock Official", ContextWindow: int64Ptr(1000000),
			MaxOutput: int64Ptr(128000), SupportsThinking: &thinking,
			ThinkingLevel: "low high max", Metadata: json.RawMessage(`{"name":"Mock Official","tool_call":true}`),
			Source: "models.dev",
		},
		{
			ID: "deepseek-v4.1-flash", Name: "DeepSeek V4.1 Flash",
			ContextWindow: int64Ptr(1000000), MaxOutput: int64Ptr(384000),
			SupportsThinking: &thinking, ThinkingLevel: "low high max",
			Metadata: json.RawMessage(`{"name":"DeepSeek V4.1 Flash","tool_call":true}`),
			Source:   "models.dev",
		},
	}
	result, err := store.importDiscoveredModels(provider.ID, discovered)
	if err != nil {
		t.Fatal(err)
	}
	if result.Created != 1 || result.Updated != 1 || len(result.Models) != 2 {
		t.Fatalf("first import result = %+v", result)
	}
	enriched := modelByModelID(result.Models, existing.ModelID)
	if enriched == nil || enriched.ContextWindow == nil || *enriched.ContextWindow != 1000000 ||
		enriched.MaxOutput == nil || *enriched.MaxOutput != 128000 ||
		enriched.SupportsThinking == nil || !*enriched.SupportsThinking ||
		enriched.ThinkingLevel != "low high max" || len(enriched.Metadata) == 0 {
		t.Fatalf("enriched model = %+v", enriched)
	}
	refreshedKey, err := store.apiKeyByID(key.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !refreshedKey.StatusStale {
		t.Fatal("model metadata import did not invalidate the existing detection")
	}

	second, err := store.importDiscoveredModels(provider.ID, discovered)
	if err != nil {
		t.Fatal(err)
	}
	if second.Created != 0 || second.Updated != 0 {
		t.Fatalf("second import should be idempotent, got %+v", second)
	}
}

func TestImageCatalogDoesNotChangeChatTest(t *testing.T) {
	store := testStore(t)
	provider, chat, key := seedKey(t, store)
	discovered := parseVolcengineModels([]byte(`{"data":[
		{"id":"doubao-seedream-5-0-pro-260628","domain":"ImageGeneration"},
		{"id":"hybrid","api_supported":{"images/generations":true,"chat/completions":true}}
	]}`))
	if len(discovered) != 2 {
		t.Fatalf("unexpected discovery: %+v", discovered)
	}
	if _, err := store.importDiscoveredModels(provider.ID, discovered[:1]); err != nil {
		t.Fatal(err)
	}
	unchanged, err := store.apiKeyByID(key.ID)
	if err != nil || unchanged.ConfigRev != key.ConfigRev {
		t.Fatalf("image import invalidated chat test: %v", err)
	}
	result, err := store.importDiscoveredModels(provider.ID, discovered)
	if err != nil {
		t.Fatal(err)
	}
	image := modelByModelID(result.Models, "doubao-seedream-5-0-pro-260628")
	if image == nil || !image.ImageOnly || image.DisplayName != "Seedream-5.0-pro" || image.DefaultTest {
		t.Fatalf("image profile = %+v", image)
	}
	if hybrid := modelByModelID(result.Models, "hybrid"); hybrid == nil || hybrid.ImageOnly {
		t.Fatalf("hybrid profile = %+v", hybrid)
	}
	if _, err := store.updateAPIKey(key.ID, APIKeyInput{Alias: key.Alias, TestModel: image.ModelID}); err == nil || !strings.Contains(err.Error(), imageTestError) {
		t.Fatalf("image as test model: %v", err)
	}
	if _, err := store.updateModel(image.ID, ModelInput{ModelID: image.ModelID, DefaultTest: true}); err == nil || !strings.Contains(err.Error(), imageTestError) {
		t.Fatalf("image as default: %v", err)
	}
	again, err := store.importDiscoveredModels(provider.ID, discovered)
	if err != nil || again.Created != 0 || again.Updated != 0 {
		t.Fatalf("repeated sync: %+v %v", again, err)
	}
	target, err := store.detectionTarget(key.ID)
	if err != nil || target.Model.ID != chat.ID || !target.Model.DefaultTest {
		t.Fatalf("chat test changed: %v", err)
	}
}

func TestDetectionPersistsOpenCodeQuota(t *testing.T) {
	store := testStore(t)
	_, _, key := seedKey(t, store)
	target := mustDetectionTarget(t, store, key.ID)
	detection := detectionFromTarget(target, statusSuccess)
	quota := &QuotaSnapshot{
		Kind: "opencode-go",
		Rolling: QuotaMeter{
			UsedUSD: 0.52520194, LimitUSD: 12, RemainingUSD: 11.47479806,
			Percent: 4.38, ResetsAt: "2026-11-14T08:24:19Z",
		},
		Weekly: QuotaMeter{
			UsedUSD: 11.50180085, LimitUSD: 30, RemainingUSD: 18.49819915,
			Percent: 38.34, ResetsAt: "2026-11-16T00:00:00Z",
		},
		Monthly: QuotaMeter{
			UsedUSD: 54.44321667, LimitUSD: 60, RemainingUSD: 5.55678333,
			Percent: 90.74, ResetsAt: "2026-11-24T01:39:00Z",
		},
		FetchedAt: nowString(),
	}
	detection.Quota = quota
	detection.QuotaFetchedAt = quota.FetchedAt
	if _, err := store.saveDetection(detection); err != nil {
		t.Fatal(err)
	}
	current, err := store.apiKeyByID(key.ID)
	if err != nil {
		t.Fatal(err)
	}
	if current.Quota == nil || current.Quota.Monthly.Percent != 90.74 ||
		current.QuotaFetchedAt != quota.FetchedAt {
		t.Fatalf("persisted quota = %+v", current.Quota)
	}
}

func TestProviderOrderPersistsAndMoves(t *testing.T) {
	store := testStore(t)
	enabled := true
	create := func(name string) Provider {
		t.Helper()
		provider, err := store.createProvider(ProviderInput{
			Name: name, PresetID: "custom", Category: "测试",
			Protocol: protocolOpenAIChat, BaseURL: "https://api.example.com/v1",
			AuthMode: authBearer, Enabled: &enabled,
		})
		if err != nil {
			t.Fatal(err)
		}
		return provider
	}
	first := create("First")
	second := create("Second")
	third := create("Third")

	assertOrder := func(want ...string) {
		t.Helper()
		providers, err := store.listProviders()
		if err != nil {
			t.Fatal(err)
		}
		if len(providers) != len(want) {
			t.Fatalf("provider count = %d, want %d", len(providers), len(want))
		}
		for index := range want {
			if providers[index].ID != want[index] {
				t.Fatalf("provider order = %+v, want %v", providers, want)
			}
		}
	}

	assertOrder(first.ID, second.ID, third.ID)
	if err := store.moveProvider(third.ID, "up"); err != nil {
		t.Fatal(err)
	}
	assertOrder(first.ID, third.ID, second.ID)
	if err := store.moveProvider(first.ID, "down"); err != nil {
		t.Fatal(err)
	}
	assertOrder(third.ID, first.ID, second.ID)
	if err := store.moveProvider(third.ID, "up"); err != nil {
		t.Fatal(err)
	}
	assertOrder(third.ID, first.ID, second.ID)
	fourth := create("Fourth")
	assertOrder(third.ID, first.ID, second.ID, fourth.ID)
}

func TestDetectionPersistsOllamaQuota(t *testing.T) {
	store := testStore(t)
	_, _, key := seedKey(t, store)
	target := mustDetectionTarget(t, store, key.ID)
	detection := detectionFromTarget(target, statusSuccess)
	included := 72.5
	allowance := 100.0
	purchased := 25.0
	quota := &QuotaSnapshot{
		Kind: "ollama",
		Ollama: &OllamaQuota{
			IncludedBalanceUSD:  &included,
			AllowanceUSD:        &allowance,
			PurchasedBalanceUSD: &purchased,
		},
		FetchedAt: nowString(),
	}
	detection.Quota = quota
	detection.QuotaFetchedAt = quota.FetchedAt
	if _, err := store.saveDetection(detection); err != nil {
		t.Fatal(err)
	}
	current, err := store.apiKeyByID(key.ID)
	if err != nil {
		t.Fatal(err)
	}
	if current.Quota == nil || current.Quota.Kind != "ollama" ||
		current.Quota.Ollama == nil || *current.Quota.Ollama.IncludedBalanceUSD != 72.5 {
		t.Fatalf("persisted Ollama quota = %+v", current.Quota)
	}
}

func TestDetectionPersistsDeepSeekBalance(t *testing.T) {
	store := testStore(t)
	_, _, key := seedKey(t, store)
	target := mustDetectionTarget(t, store, key.ID)
	detection := detectionFromTarget(target, statusSuccess)
	quota := &QuotaSnapshot{
		Kind: "deepseek",
		DeepSeek: &DeepSeekQuota{
			IsAvailable: true,
			Balances: []DeepSeekBalanceInfo{{
				Currency: "CNY", TotalBalance: "12.34",
				GrantedBalance: "2.34", ToppedUpBalance: "10.00",
			}},
		},
		FetchedAt: nowString(),
	}
	detection.Quota = quota
	detection.QuotaFetchedAt = quota.FetchedAt
	if _, err := store.saveDetection(detection); err != nil {
		t.Fatal(err)
	}
	current, err := store.apiKeyByID(key.ID)
	if err != nil {
		t.Fatal(err)
	}
	if current.Quota == nil || current.Quota.Kind != "deepseek" ||
		current.Quota.DeepSeek == nil || len(current.Quota.DeepSeek.Balances) != 1 ||
		current.Quota.DeepSeek.Balances[0].TotalBalance != "12.34" {
		t.Fatalf("persisted DeepSeek balance = %+v", current.Quota)
	}
}

func modelByModelID(models []ModelConfig, modelID string) *ModelConfig {
	for index := range models {
		if models[index].ModelID == modelID {
			return &models[index]
		}
	}
	return nil
}

func mustDetectionTarget(t *testing.T, store *keyStore, keyID string) DetectionTarget {
	t.Helper()
	target, err := store.detectionTarget(keyID)
	if err != nil {
		t.Fatal(err)
	}
	return target
}

func detectionFromTarget(target DetectionTarget, status string) Detection {
	started := time.Now().UTC()
	return Detection{
		KeyID: target.Key.ID, ProviderID: target.Provider.ID,
		ProviderName: target.Provider.Name, KeyAlias: target.Key.Alias,
		ModelID: target.Model.ModelID, Protocol: target.Provider.Protocol,
		BaseURL: target.Provider.BaseURL, Status: status, Detail: "调用成功",
		HTTPStatus: 200, DurationMS: 12, Fingerprint: target.Fingerprint,
		StartedAt:  started.Format(time.RFC3339Nano),
		FinishedAt: started.Add(12 * time.Millisecond).Format(time.RFC3339Nano),
		ConfigRev:  target.ConfigRev,
	}
}

func int64Ptr(value int64) *int64 {
	return &value
}
