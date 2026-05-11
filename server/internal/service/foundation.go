package service

import (
	"context"

	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/nornia/go-admin-starter/server/internal/model/entity"
	"github.com/nornia/go-admin-starter/server/internal/model/input"
	"github.com/nornia/go-admin-starter/server/internal/model/output"
)

type IDictionary interface {
	Create(ctx context.Context, in input.DictionaryInput) (uint64, error)
	GetList(ctx context.Context, in input.DictionaryInput) (output.RowsOutput[entity.SysDictionaries], error)
	GetDetail(ctx context.Context, in input.IDInput) (entity.SysDictionaries, error)
	Update(ctx context.Context, in input.DictionaryInput) error
	Delete(ctx context.Context, in input.IDInput) error
	DetailCreate(ctx context.Context, in input.DictionaryDetailInput) (uint64, error)
	DetailGetList(ctx context.Context, in input.DictionaryDetailInput) (output.RowsOutput[entity.SysDictionaryDetails], error)
	DetailGetDetail(ctx context.Context, in input.IDInput) (entity.SysDictionaryDetails, error)
	DetailGetByType(ctx context.Context, dictType string) ([]entity.SysDictionaryDetails, error)
	DetailUpdate(ctx context.Context, in input.DictionaryDetailInput) error
	DetailDelete(ctx context.Context, in input.IDInput) error
}

type IConfig interface {
	Create(ctx context.Context, in input.ConfigInput) (uint64, error)
	GetList(ctx context.Context, in input.ConfigInput) (output.RowsOutput[entity.SysConfig], error)
	GetDetail(ctx context.Context, in input.IDInput) (entity.SysConfig, error)
	GetByKey(ctx context.Context, key string) (entity.SysConfig, error)
	Update(ctx context.Context, in input.ConfigInput) error
	Delete(ctx context.Context, in input.IDInput) error
}

type ILog interface {
	OperationList(ctx context.Context, in input.LogListInput) (output.RowsOutput[entity.SysOperationRecords], error)
	OperationDetail(ctx context.Context, in input.IDInput) (entity.SysOperationRecords, error)
	OperationDelete(ctx context.Context, in input.IDsInput) error
	LoginList(ctx context.Context, in input.LogListInput) (output.RowsOutput[entity.SysLoginLogs], error)
	LoginDetail(ctx context.Context, in input.IDInput) (entity.SysLoginLogs, error)
	LoginDelete(ctx context.Context, in input.IDsInput) error
}

type IPreference interface {
	GetCurrent(ctx context.Context) (output.UserPreference, error)
	UpdateCurrent(ctx context.Context, in input.PreferenceUpdateInput) error
}

type IFile interface {
	Upload(ctx context.Context, r *ghttp.Request, in input.FileUploadInput) (entity.ExaFileUploadAndDownloads, error)
	GetList(ctx context.Context, in input.FileListInput) (output.RowsOutput[entity.ExaFileUploadAndDownloads], error)
	GetDetail(ctx context.Context, in input.IDInput) (entity.ExaFileUploadAndDownloads, error)
	Delete(ctx context.Context, in input.IDsInput) error
}

var localDictionary IDictionary
var localConfig IConfig
var localLog ILog
var localPreference IPreference
var localFile IFile

func Dictionary() IDictionary {
	if localDictionary == nil {
		panic("service Dictionary is not registered")
	}
	return localDictionary
}
func RegisterDictionary(i IDictionary) { localDictionary = i }
func Config() IConfig {
	if localConfig == nil {
		panic("service Config is not registered")
	}
	return localConfig
}
func RegisterConfig(i IConfig) { localConfig = i }
func Log() ILog {
	if localLog == nil {
		panic("service Log is not registered")
	}
	return localLog
}
func RegisterLog(i ILog) { localLog = i }
func Preference() IPreference {
	if localPreference == nil {
		panic("service Preference is not registered")
	}
	return localPreference
}
func RegisterPreference(i IPreference) { localPreference = i }
func File() IFile {
	if localFile == nil {
		panic("service File is not registered")
	}
	return localFile
}
func RegisterFile(i IFile) { localFile = i }
