package service

import (
	"github.com/ai-gateway-hub/backend/internal/model"
	"github.com/ai-gateway-hub/backend/internal/repository"
)

type SettingService struct {
	repo *repository.SettingRepo
}

func NewSettingService(repo *repository.SettingRepo) *SettingService {
	return &SettingService{repo: repo}
}

func (s *SettingService) Get(tenantID string) (*model.TenantSettings, error) {
	settings, err := s.repo.GetByTenant(tenantID)
	if err != nil {
		return nil, err
	}

	return &model.TenantSettings{
		PlatformName:     getStr(settings, "platformName", "AI Gateway Hub"),
		DefaultLanguage:  getStr(settings, "defaultLanguage", "zh-CN"),
		Timezone:         getStr(settings, "timezone", "Asia/Shanghai"),
		DataRetention:    getStr(settings, "dataRetention", "90days"),
		Theme:            getStr(settings, "theme", "light"),
		Force2FA:         getBool(settings, "force2FA"),
		AutoKeyRotation:  getBool(settings, "autoKeyRotation"),
		IPWhitelist:      getBool(settings, "ipWhitelist"),
		SensitiveDataDet: getBool(settings, "sensitiveDataDet"),
	}, nil
}

func (s *SettingService) Update(tenantID string, settings map[string]interface{}) error {
	for key, value := range settings {
		strVal := ""
		switch v := value.(type) {
		case string:
			strVal = v
		case bool:
			if v {
				strVal = "true"
			} else {
				strVal = "false"
			}
		}
		if err := s.repo.Upsert(tenantID, key, strVal); err != nil {
			return err
		}
	}
	return nil
}

func getStr(m map[string]string, key, def string) string {
	if v, ok := m[key]; ok {
		return v
	}
	return def
}

func getBool(m map[string]string, key string) bool {
	return m[key] == "true"
}
