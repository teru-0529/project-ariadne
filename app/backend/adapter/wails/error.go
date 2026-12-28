package wails

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/teru-0529/project-ariadne/app/backend/appbase"
	"github.com/teru-0529/project-ariadne/app/backend/service/public"
)

// SECTION: Error Conversion

// FUNCTION: Private Function
func handleError(ctx *appbase.AppContext, err error) *public.BackendError {
	appbase.Error(ctx, err)

	return &public.BackendError{
		ErrorType: "Backend",
		Message:   toErrorMessage(err),
	}
}

// FUNCTION: Private Function
func toErrorMessage(err error) string {
	resolvedError := appbase.ResolveError(err)

	switch resolvedError {
	case appbase.ErrFileNotFound:
		return "ariadne.yamlが存在しません。"
	case appbase.ErrFileAlreadyExists:
		return "ariadne.yamlが既に存在します。"
	case appbase.ErrReadFailure:
		return "ariadne.yamlを読み込めません。"
	case appbase.ErrWriteFailure:
		return "ariadne.yamlを保存できません。"
	case appbase.ErrInvalidData:
		return "ariadne.yamlのデータ内容が不正です。"
	case appbase.ErrAriadneModified:
		return "設計データが外部で変更されました。"
	}

	if versionError, ok := resolvedError.(*appbase.UnsupportedSchemaVersionError); ok {
		versions := make([]string, len(versionError.SupportedVersions))
		for i, version := range versionError.SupportedVersions {
			versions[i] = strconv.Itoa(version)
		}
		return fmt.Sprintf(
			"非対応のSchema Versionです。\n現在：%d ／ 対応：%s",
			versionError.ActualVersion,
			strings.Join(versions, ", "),
		)
	}

	return "予期しないエラーが発生しました。"
}
