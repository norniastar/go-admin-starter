package foundation

import (
	"context"
	"path/filepath"
	"strings"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gfile"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/nornia/go-admin-starter/server/internal/consts"
	"github.com/nornia/go-admin-starter/server/internal/dao"
	"github.com/nornia/go-admin-starter/server/internal/model/entity"
	"github.com/nornia/go-admin-starter/server/internal/model/input"
	"github.com/nornia/go-admin-starter/server/internal/model/output"
	"github.com/nornia/go-admin-starter/server/internal/service"
	authutil "github.com/nornia/go-admin-starter/server/internal/utility/auth"
	apperrors "github.com/nornia/go-admin-starter/server/internal/utility/errors"
)

type sDictionary struct{}
type sConfig struct{}
type sLog struct{}
type sPreference struct{}
type sFile struct{}

func init() {
	service.RegisterDictionary(&sDictionary{})
	service.RegisterConfig(&sConfig{})
	service.RegisterLog(&sLog{})
	service.RegisterPreference(&sPreference{})
	service.RegisterFile(&sFile{})
}

func (s *sDictionary) Create(ctx context.Context, in input.DictionaryInput) (uint64, error) {
	if exists, err := dictionaryTypeExists(ctx, in.Type, 0); err != nil || exists {
		if err != nil {
			return 0, err
		}
		return 0, apperrors.NewCode(consts.CodeParams, "字典类型已存在")
	}
	if in.Status == 0 {
		in.Status = 1
	}
	result, err := dao.SysDictionaries.Ctx(ctx).Data(g.Map{
		dao.SysDictionaries.Columns().Name:        in.Name,
		dao.SysDictionaries.Columns().Type:        in.Type,
		dao.SysDictionaries.Columns().Status:      in.Status,
		dao.SysDictionaries.Columns().Description: in.Description,
	}).Insert()
	if err != nil {
		return 0, err
	}
	id, err := result.LastInsertId()
	return uint64(id), err
}

func (s *sDictionary) GetList(ctx context.Context, in input.DictionaryInput) (output.RowsOutput[entity.SysDictionaries], error) {
	page := in.PageInput.Normalize()
	model := dao.SysDictionaries.Ctx(ctx).WhereNull(dao.SysDictionaries.Columns().DeletedAt)
	if in.Name != "" {
		model = model.WhereLike(dao.SysDictionaries.Columns().Name, "%"+in.Name+"%")
	}
	if in.Type != "" {
		model = model.WhereLike(dao.SysDictionaries.Columns().Type, "%"+in.Type+"%")
	}
	var rows []entity.SysDictionaries
	var total int
	err := model.Page(page.Page, page.PageSize).OrderDesc(dao.SysDictionaries.Columns().Id).ScanAndCount(&rows, &total, false)
	return output.RowsOutput[entity.SysDictionaries]{List: rows, Total: total, Page: page.Page, PageSize: page.PageSize}, err
}

func (s *sDictionary) GetDetail(ctx context.Context, in input.IDInput) (entity.SysDictionaries, error) {
	var row entity.SysDictionaries
	err := dao.SysDictionaries.Ctx(ctx).Where(dao.SysDictionaries.Columns().Id, in.Id).WhereNull(dao.SysDictionaries.Columns().DeletedAt).Scan(&row)
	if err != nil {
		return row, err
	}
	if row.Id == 0 {
		return row, apperrors.NewCode(consts.CodeNotFound, "字典不存在")
	}
	return row, nil
}

func (s *sDictionary) Update(ctx context.Context, in input.DictionaryInput) error {
	if exists, err := dictionaryTypeExists(ctx, in.Type, in.Id); err != nil || exists {
		if err != nil {
			return err
		}
		return apperrors.NewCode(consts.CodeParams, "字典类型已存在")
	}
	_, err := dao.SysDictionaries.Ctx(ctx).Where(dao.SysDictionaries.Columns().Id, in.Id).WhereNull(dao.SysDictionaries.Columns().DeletedAt).Data(g.Map{
		dao.SysDictionaries.Columns().Name:        in.Name,
		dao.SysDictionaries.Columns().Type:        in.Type,
		dao.SysDictionaries.Columns().Status:      in.Status,
		dao.SysDictionaries.Columns().Description: in.Description,
	}).Update()
	return err
}

func (s *sDictionary) Delete(ctx context.Context, in input.IDInput) error {
	_, err := dao.SysDictionaries.Ctx(ctx).Where(dao.SysDictionaries.Columns().Id, in.Id).WhereNull(dao.SysDictionaries.Columns().DeletedAt).Data(g.Map{dao.SysDictionaries.Columns().DeletedAt: gtime.Now()}).Update()
	return err
}

func (s *sDictionary) DetailCreate(ctx context.Context, in input.DictionaryDetailInput) (uint64, error) {
	if in.Status == 0 {
		in.Status = 1
	}
	result, err := dao.SysDictionaryDetails.Ctx(ctx).Data(detailData(in)).Insert()
	if err != nil {
		return 0, err
	}
	id, err := result.LastInsertId()
	return uint64(id), err
}

func (s *sDictionary) DetailGetList(ctx context.Context, in input.DictionaryDetailInput) (output.RowsOutput[entity.SysDictionaryDetails], error) {
	page := in.PageInput.Normalize()
	model := dao.SysDictionaryDetails.Ctx(ctx).WhereNull(dao.SysDictionaryDetails.Columns().DeletedAt)
	if in.SysDictionaryId > 0 {
		model = model.Where(dao.SysDictionaryDetails.Columns().SysDictionaryId, in.SysDictionaryId)
	}
	var rows []entity.SysDictionaryDetails
	var total int
	err := model.Page(page.Page, page.PageSize).OrderAsc(dao.SysDictionaryDetails.Columns().Sort).OrderAsc(dao.SysDictionaryDetails.Columns().Id).ScanAndCount(&rows, &total, false)
	return output.RowsOutput[entity.SysDictionaryDetails]{List: rows, Total: total, Page: page.Page, PageSize: page.PageSize}, err
}

func (s *sDictionary) DetailGetDetail(ctx context.Context, in input.IDInput) (entity.SysDictionaryDetails, error) {
	var row entity.SysDictionaryDetails
	err := dao.SysDictionaryDetails.Ctx(ctx).Where(dao.SysDictionaryDetails.Columns().Id, in.Id).WhereNull(dao.SysDictionaryDetails.Columns().DeletedAt).Scan(&row)
	if err != nil {
		return row, err
	}
	if row.Id == 0 {
		return row, apperrors.NewCode(consts.CodeNotFound, "字典详情不存在")
	}
	return row, nil
}

func (s *sDictionary) DetailGetByType(ctx context.Context, dictType string) ([]entity.SysDictionaryDetails, error) {
	var dict entity.SysDictionaries
	err := dao.SysDictionaries.Ctx(ctx).Where(dao.SysDictionaries.Columns().Type, dictType).WhereNull(dao.SysDictionaries.Columns().DeletedAt).Scan(&dict)
	if err != nil || dict.Id == 0 {
		return []entity.SysDictionaryDetails{}, err
	}
	var rows []entity.SysDictionaryDetails
	err = dao.SysDictionaryDetails.Ctx(ctx).Where(dao.SysDictionaryDetails.Columns().SysDictionaryId, dict.Id).WhereNull(dao.SysDictionaryDetails.Columns().DeletedAt).OrderAsc(dao.SysDictionaryDetails.Columns().Sort).Scan(&rows)
	return rows, err
}

func (s *sDictionary) DetailUpdate(ctx context.Context, in input.DictionaryDetailInput) error {
	_, err := dao.SysDictionaryDetails.Ctx(ctx).Where(dao.SysDictionaryDetails.Columns().Id, in.Id).WhereNull(dao.SysDictionaryDetails.Columns().DeletedAt).Data(detailData(in)).Update()
	return err
}

func (s *sDictionary) DetailDelete(ctx context.Context, in input.IDInput) error {
	_, err := dao.SysDictionaryDetails.Ctx(ctx).Where(dao.SysDictionaryDetails.Columns().Id, in.Id).WhereNull(dao.SysDictionaryDetails.Columns().DeletedAt).Data(g.Map{dao.SysDictionaryDetails.Columns().DeletedAt: gtime.Now()}).Update()
	return err
}

func dictionaryTypeExists(ctx context.Context, dictType string, excludeID uint64) (bool, error) {
	model := dao.SysDictionaries.Ctx(ctx).Where(dao.SysDictionaries.Columns().Type, dictType).WhereNull(dao.SysDictionaries.Columns().DeletedAt)
	if excludeID > 0 {
		model = model.WhereNot(dao.SysDictionaries.Columns().Id, excludeID)
	}
	count, err := model.Count()
	return count > 0, err
}

func detailData(in input.DictionaryDetailInput) g.Map {
	return g.Map{
		dao.SysDictionaryDetails.Columns().Label:           in.Label,
		dao.SysDictionaryDetails.Columns().Value:           in.Value,
		dao.SysDictionaryDetails.Columns().Extend:          in.Extend,
		dao.SysDictionaryDetails.Columns().Status:          in.Status,
		dao.SysDictionaryDetails.Columns().Sort:            in.Sort,
		dao.SysDictionaryDetails.Columns().SysDictionaryId: in.SysDictionaryId,
	}
}

func (s *sConfig) Create(ctx context.Context, in input.ConfigInput) (uint64, error) {
	if exists, err := configKeyExists(ctx, in.ConfigKey, 0); err != nil || exists {
		if err != nil {
			return 0, err
		}
		return 0, apperrors.NewCode(consts.CodeParams, "配置键已存在")
	}
	if in.ConfigType == 0 {
		in.ConfigType = 1
	}
	result, err := dao.SysConfig.Ctx(ctx).Data(configData(in)).Insert()
	if err != nil {
		return 0, err
	}
	id, err := result.LastInsertId()
	return uint64(id), err
}

func (s *sConfig) GetList(ctx context.Context, in input.ConfigInput) (output.RowsOutput[entity.SysConfig], error) {
	page := in.PageInput.Normalize()
	model := dao.SysConfig.Ctx(ctx).WhereNull(dao.SysConfig.Columns().DeletedAt)
	if in.ConfigName != "" {
		model = model.WhereLike(dao.SysConfig.Columns().ConfigName, "%"+in.ConfigName+"%")
	}
	if in.ConfigKey != "" {
		model = model.WhereLike(dao.SysConfig.Columns().ConfigKey, "%"+in.ConfigKey+"%")
	}
	var rows []entity.SysConfig
	var total int
	err := model.Page(page.Page, page.PageSize).OrderDesc(dao.SysConfig.Columns().Id).ScanAndCount(&rows, &total, false)
	return output.RowsOutput[entity.SysConfig]{List: rows, Total: total, Page: page.Page, PageSize: page.PageSize}, err
}

func (s *sConfig) GetDetail(ctx context.Context, in input.IDInput) (entity.SysConfig, error) {
	var row entity.SysConfig
	err := dao.SysConfig.Ctx(ctx).Where(dao.SysConfig.Columns().Id, in.Id).WhereNull(dao.SysConfig.Columns().DeletedAt).Scan(&row)
	if err != nil {
		return row, err
	}
	if row.Id == 0 {
		return row, apperrors.NewCode(consts.CodeNotFound, "配置不存在")
	}
	return row, nil
}

func (s *sConfig) GetByKey(ctx context.Context, key string) (entity.SysConfig, error) {
	var row entity.SysConfig
	err := dao.SysConfig.Ctx(ctx).Where(dao.SysConfig.Columns().ConfigKey, key).WhereNull(dao.SysConfig.Columns().DeletedAt).Scan(&row)
	if err != nil {
		return row, err
	}
	if row.Id == 0 {
		return row, apperrors.NewCode(consts.CodeNotFound, "配置不存在")
	}
	return row, nil
}

func (s *sConfig) Update(ctx context.Context, in input.ConfigInput) error {
	if exists, err := configKeyExists(ctx, in.ConfigKey, in.Id); err != nil || exists {
		if err != nil {
			return err
		}
		return apperrors.NewCode(consts.CodeParams, "配置键已存在")
	}
	_, err := dao.SysConfig.Ctx(ctx).Where(dao.SysConfig.Columns().Id, in.Id).WhereNull(dao.SysConfig.Columns().DeletedAt).Data(configData(in)).Update()
	return err
}

func (s *sConfig) Delete(ctx context.Context, in input.IDInput) error {
	_, err := dao.SysConfig.Ctx(ctx).Where(dao.SysConfig.Columns().Id, in.Id).WhereNull(dao.SysConfig.Columns().DeletedAt).Data(g.Map{dao.SysConfig.Columns().DeletedAt: gtime.Now()}).Update()
	return err
}

func configKeyExists(ctx context.Context, key string, excludeID uint64) (bool, error) {
	model := dao.SysConfig.Ctx(ctx).Where(dao.SysConfig.Columns().ConfigKey, key).WhereNull(dao.SysConfig.Columns().DeletedAt)
	if excludeID > 0 {
		model = model.WhereNot(dao.SysConfig.Columns().Id, excludeID)
	}
	count, err := model.Count()
	return count > 0, err
}

func configData(in input.ConfigInput) g.Map {
	return g.Map{
		dao.SysConfig.Columns().ConfigName:  in.ConfigName,
		dao.SysConfig.Columns().ConfigKey:   in.ConfigKey,
		dao.SysConfig.Columns().ConfigValue: in.ConfigValue,
		dao.SysConfig.Columns().ConfigType:  in.ConfigType,
		dao.SysConfig.Columns().Remark:      in.Remark,
	}
}

func (s *sLog) OperationList(ctx context.Context, in input.LogListInput) (output.RowsOutput[entity.SysOperationRecords], error) {
	page := in.PageInput.Normalize()
	model := dao.SysOperationRecords.Ctx(ctx).WhereNull(dao.SysOperationRecords.Columns().DeletedAt)
	if in.Path != "" {
		model = model.WhereLike(dao.SysOperationRecords.Columns().Path, "%"+in.Path+"%")
	}
	if in.Method != "" {
		model = model.Where(dao.SysOperationRecords.Columns().Method, strings.ToUpper(in.Method))
	}
	var rows []entity.SysOperationRecords
	var total int
	err := model.Page(page.Page, page.PageSize).OrderDesc(dao.SysOperationRecords.Columns().Id).ScanAndCount(&rows, &total, false)
	return output.RowsOutput[entity.SysOperationRecords]{List: rows, Total: total, Page: page.Page, PageSize: page.PageSize}, err
}

func (s *sLog) OperationDetail(ctx context.Context, in input.IDInput) (entity.SysOperationRecords, error) {
	var row entity.SysOperationRecords
	err := dao.SysOperationRecords.Ctx(ctx).Where(dao.SysOperationRecords.Columns().Id, in.Id).WhereNull(dao.SysOperationRecords.Columns().DeletedAt).Scan(&row)
	if err != nil {
		return row, err
	}
	if row.Id == 0 {
		return row, apperrors.NewCode(consts.CodeNotFound, "操作日志不存在")
	}
	return row, nil
}

func (s *sLog) OperationDelete(ctx context.Context, in input.IDsInput) error {
	_, err := dao.SysOperationRecords.Ctx(ctx).WhereIn(dao.SysOperationRecords.Columns().Id, in.Ids).WhereNull(dao.SysOperationRecords.Columns().DeletedAt).Data(g.Map{dao.SysOperationRecords.Columns().DeletedAt: gtime.Now()}).Update()
	return err
}

func (s *sLog) LoginList(ctx context.Context, in input.LogListInput) (output.RowsOutput[entity.SysLoginLogs], error) {
	page := in.PageInput.Normalize()
	model := dao.SysLoginLogs.Ctx(ctx).WhereNull(dao.SysLoginLogs.Columns().DeletedAt)
	if in.Username != "" {
		model = model.WhereLike(dao.SysLoginLogs.Columns().Username, "%"+in.Username+"%")
	}
	if in.Status > 0 {
		model = model.Where(dao.SysLoginLogs.Columns().Status, in.Status)
	}
	var rows []entity.SysLoginLogs
	var total int
	err := model.Page(page.Page, page.PageSize).OrderDesc(dao.SysLoginLogs.Columns().Id).ScanAndCount(&rows, &total, false)
	return output.RowsOutput[entity.SysLoginLogs]{List: rows, Total: total, Page: page.Page, PageSize: page.PageSize}, err
}

func (s *sLog) LoginDetail(ctx context.Context, in input.IDInput) (entity.SysLoginLogs, error) {
	var row entity.SysLoginLogs
	err := dao.SysLoginLogs.Ctx(ctx).Where(dao.SysLoginLogs.Columns().Id, in.Id).WhereNull(dao.SysLoginLogs.Columns().DeletedAt).Scan(&row)
	if err != nil {
		return row, err
	}
	if row.Id == 0 {
		return row, apperrors.NewCode(consts.CodeNotFound, "登录日志不存在")
	}
	return row, nil
}

func (s *sLog) LoginDelete(ctx context.Context, in input.IDsInput) error {
	_, err := dao.SysLoginLogs.Ctx(ctx).WhereIn(dao.SysLoginLogs.Columns().Id, in.Ids).WhereNull(dao.SysLoginLogs.Columns().DeletedAt).Data(g.Map{dao.SysLoginLogs.Columns().DeletedAt: gtime.Now()}).Update()
	return err
}

func (s *sPreference) GetCurrent(ctx context.Context) (output.UserPreference, error) {
	claims, ok := authutil.FromContext(ctx)
	if !ok {
		return output.UserPreference{}, apperrors.NewCode(consts.CodeUnauthorized, "未登录或 Token 无效")
	}
	preference := output.UserPreference{ThemeMode: "system", SidebarMode: "sidebar", LayoutMode: "default"}
	var row entity.SysUserPreferences
	err := dao.SysUserPreferences.Ctx(ctx).Where(dao.SysUserPreferences.Columns().UserId, claims.UserID).WhereNull(dao.SysUserPreferences.Columns().DeletedAt).Scan(&row)
	if err != nil {
		return preference, err
	}
	if row.Id == 0 {
		return preference, nil
	}
	return output.UserPreference{ThemeMode: row.ThemeMode, SidebarMode: row.SidebarMode, LayoutMode: row.LayoutMode}, nil
}

func (s *sPreference) UpdateCurrent(ctx context.Context, in input.PreferenceUpdateInput) error {
	claims, ok := authutil.FromContext(ctx)
	if !ok {
		return apperrors.NewCode(consts.CodeUnauthorized, "未登录或 Token 无效")
	}
	if !validPreference(in) {
		return apperrors.NewCode(consts.CodeParams, "用户偏好参数错误")
	}
	count, err := dao.SysUserPreferences.Ctx(ctx).Where(dao.SysUserPreferences.Columns().UserId, claims.UserID).WhereNull(dao.SysUserPreferences.Columns().DeletedAt).Count()
	if err != nil {
		return err
	}
	data := g.Map{
		dao.SysUserPreferences.Columns().ThemeMode:   in.ThemeMode,
		dao.SysUserPreferences.Columns().SidebarMode: in.SidebarMode,
		dao.SysUserPreferences.Columns().LayoutMode:  in.LayoutMode,
	}
	if count == 0 {
		data[dao.SysUserPreferences.Columns().UserId] = claims.UserID
		_, err = dao.SysUserPreferences.Ctx(ctx).Data(data).Insert()
		return err
	}
	_, err = dao.SysUserPreferences.Ctx(ctx).Where(dao.SysUserPreferences.Columns().UserId, claims.UserID).WhereNull(dao.SysUserPreferences.Columns().DeletedAt).Data(data).Update()
	return err
}

func validPreference(in input.PreferenceUpdateInput) bool {
	return (in.ThemeMode == "system" || in.ThemeMode == "light" || in.ThemeMode == "dark") &&
		(in.SidebarMode == "inset" || in.SidebarMode == "floating" || in.SidebarMode == "sidebar") &&
		(in.LayoutMode == "default" || in.LayoutMode == "compact" || in.LayoutMode == "full")
}

func (s *sFile) Upload(ctx context.Context, r *ghttp.Request, in input.FileUploadInput) (entity.ExaFileUploadAndDownloads, error) {
	file := r.GetUploadFile("file")
	if file == nil {
		return entity.ExaFileUploadAndDownloads{}, apperrors.NewCode(consts.CodeParams, "请选择上传文件")
	}
	maxSize := g.Cfg().MustGet(ctx, "upload.maxSize", 10485760).Int64()
	if file.Size > maxSize {
		return entity.ExaFileUploadAndDownloads{}, apperrors.NewCode(consts.CodeParams, "文件大小超过限制")
	}
	basePath := g.Cfg().MustGet(ctx, "upload.localPath", "./resource/upload").String()
	staticPrefix := g.Cfg().MustGet(ctx, "upload.staticPrefix", "/static/upload").String()
	dateDir := gtime.Now().Format("Ymd")
	saveDir := filepath.Join(basePath, dateDir)
	savedName, err := file.Save(saveDir, true)
	if err != nil {
		return entity.ExaFileUploadAndDownloads{}, err
	}
	fileKey := filepath.ToSlash(filepath.Join(dateDir, savedName))
	url := strings.TrimRight(staticPrefix, "/") + "/" + fileKey
	result, err := dao.ExaFileUploadAndDownloads.Ctx(ctx).Data(g.Map{
		dao.ExaFileUploadAndDownloads.Columns().Name:        file.Filename,
		dao.ExaFileUploadAndDownloads.Columns().Url:         url,
		dao.ExaFileUploadAndDownloads.Columns().Tag:         in.Tag,
		dao.ExaFileUploadAndDownloads.Columns().FileKey:     fileKey,
		dao.ExaFileUploadAndDownloads.Columns().FileType:    file.Header.Get("Content-Type"),
		dao.ExaFileUploadAndDownloads.Columns().FileSize:    file.Size,
		dao.ExaFileUploadAndDownloads.Columns().StorageType: "local",
	}).Insert()
	if err != nil {
		return entity.ExaFileUploadAndDownloads{}, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return entity.ExaFileUploadAndDownloads{}, err
	}
	return s.GetDetail(ctx, input.IDInput{Id: uint64(id)})
}

func (s *sFile) GetList(ctx context.Context, in input.FileListInput) (output.RowsOutput[entity.ExaFileUploadAndDownloads], error) {
	page := in.PageInput.Normalize()
	model := dao.ExaFileUploadAndDownloads.Ctx(ctx).WhereNull(dao.ExaFileUploadAndDownloads.Columns().DeletedAt)
	if in.Name != "" {
		model = model.WhereLike(dao.ExaFileUploadAndDownloads.Columns().Name, "%"+in.Name+"%")
	}
	if in.Tag != "" {
		model = model.Where(dao.ExaFileUploadAndDownloads.Columns().Tag, in.Tag)
	}
	var rows []entity.ExaFileUploadAndDownloads
	var total int
	err := model.Page(page.Page, page.PageSize).OrderDesc(dao.ExaFileUploadAndDownloads.Columns().Id).ScanAndCount(&rows, &total, false)
	return output.RowsOutput[entity.ExaFileUploadAndDownloads]{List: rows, Total: total, Page: page.Page, PageSize: page.PageSize}, err
}

func (s *sFile) GetDetail(ctx context.Context, in input.IDInput) (entity.ExaFileUploadAndDownloads, error) {
	var row entity.ExaFileUploadAndDownloads
	err := dao.ExaFileUploadAndDownloads.Ctx(ctx).Where(dao.ExaFileUploadAndDownloads.Columns().Id, in.Id).WhereNull(dao.ExaFileUploadAndDownloads.Columns().DeletedAt).Scan(&row)
	if err != nil {
		return row, err
	}
	if row.Id == 0 {
		return row, apperrors.NewCode(consts.CodeNotFound, "文件不存在")
	}
	return row, nil
}

func (s *sFile) Delete(ctx context.Context, in input.IDsInput) error {
	var rows []entity.ExaFileUploadAndDownloads
	err := dao.ExaFileUploadAndDownloads.Ctx(ctx).WhereIn(dao.ExaFileUploadAndDownloads.Columns().Id, in.Ids).WhereNull(dao.ExaFileUploadAndDownloads.Columns().DeletedAt).Scan(&rows)
	if err != nil {
		return err
	}
	basePath := g.Cfg().MustGet(ctx, "upload.localPath", "./resource/upload").String()
	for _, row := range rows {
		if row.FileKey != "" {
			_ = gfile.Remove(filepath.Join(basePath, row.FileKey))
		}
	}
	_, err = dao.ExaFileUploadAndDownloads.Ctx(ctx).WhereIn(dao.ExaFileUploadAndDownloads.Columns().Id, in.Ids).WhereNull(dao.ExaFileUploadAndDownloads.Columns().DeletedAt).Data(g.Map{dao.ExaFileUploadAndDownloads.Columns().DeletedAt: gtime.Now()}).Update()
	return err
}
