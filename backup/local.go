package backup

import (
	"pixelpet/pet"
	"encoding/json"
	"os"
	"path/filepath"
)

// ============================================================================
// 本地存档 —— 本地优先,GitHub 是灾备副本。断网照样养。
//
// 存档放 os.UserConfigDir(),三平台路径自动处理:
//   Windows: %AppData%\pixelpet\save.json
//   macOS:   ~/Library/Application Support/pixelpet/save.json
//   Linux:   ~/.config/pixelpet/save.json
// ============================================================================

const appDir = "pixelpet"
const saveFile = "save.json"

// SaveDir 返回三平台正确的存档目录,必要时创建。
func SaveDir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(base, appDir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return dir, nil
}

// SavePath 返回存档文件完整路径。
func SavePath() (string, error) {
	dir, err := SaveDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, saveFile), nil
}

// Load 读取本地存档。文件不存在返回 (nil, nil),由上层决定是否孵化新宠物
// 或从 GitHub 恢复。
func Load() (*pet.SaveData, error) {
	path, err := SavePath()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var save pet.SaveData
	if err := json.Unmarshal(data, &save); err != nil {
		return nil, err
	}
	return &save, nil
}

// Save 原子写入本地存档(先写临时文件再 rename,防止写一半崩溃损坏存档)。
func Save(save *pet.SaveData) error {
	path, err := SavePath()
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(save, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// Exists 判断本地是否已有存档(崩溃恢复流程用)。
func Exists() bool {
	path, err := SavePath()
	if err != nil {
		return false
	}
	_, err = os.Stat(path)
	return err == nil
}
