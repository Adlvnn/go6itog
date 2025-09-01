package encoding

import (
	"encoding/json"
	"fmt"
	"os"

	"gopkg.in/yaml.v3"

	"github.com/hive-bootcamp/final-project-encoding-go/models"
)

// JSONData тип для перекодирования из JSON в YAML
type JSONData struct {
	DockerCompose *models.DockerCompose
	FileInput     string
	FileOutput    string
}

// YAMLData тип для перекодирования из YAML в JSON
type YAMLData struct {
	DockerCompose *models.DockerCompose
	FileInput     string
	FileOutput    string
}

// MyEncoder интерфейс для структур YAMLData и JSONData
type MyEncoder interface {
	Encoding() error
}

// Encoding перекодирует файл из JSON в YAML
func (j *JSONData) Encoding() error {
	// 1. Читаем JSON-файл
	data, err := os.ReadFile(j.FileInput)
	if err != nil {
		return fmt.Errorf("не удалось прочитать JSON-файл: %w", err)
	}

	// 2. Десериализуем JSON → структуру DockerCompose
	var dc models.DockerCompose
	if err := json.Unmarshal(data, &dc); err != nil {
		return fmt.Errorf("не удалось распарсить JSON: %w", err)
	}
	j.DockerCompose = &dc

	// 3. Сериализуем структуру → YAML
	yamlData, err := yaml.Marshal(&dc)
	if err != nil {
		return fmt.Errorf("не удалось преобразовать в YAML: %w", err)
	}

	// 4. Записываем YAML в файл
	if err := os.WriteFile(j.FileOutput, yamlData, 0644); err != nil {
		return fmt.Errorf("не удалось записать YAML-файл: %w", err)
	}

	return nil
}

// Encoding перекодирует файл из YAML в JSON
func (y *YAMLData) Encoding() error {
	// 1. Читаем YAML-файл
	data, err := os.ReadFile(y.FileInput)
	if err != nil {
		return fmt.Errorf("не удалось прочитать YAML-файл: %w", err)
	}

	// 2. Десериализуем YAML → структуру DockerCompose
	var dc models.DockerCompose
	if err := yaml.Unmarshal(data, &dc); err != nil {
		return fmt.Errorf("не удалось распарсить YAML: %w", err)
	}
	y.DockerCompose = &dc

	// 3. Сериализуем структуру → JSON (с отступами для читаемости)
	jsonData, err := json.MarshalIndent(&dc, "", "  ")
	if err != nil {
		return fmt.Errorf("не удалось преобразовать в JSON: %w", err)
	}

	// 4. Записываем JSON в файл
	if err := os.WriteFile(y.FileOutput, jsonData, 0644); err != nil {
		return fmt.Errorf("не удалось записать JSON-файл: %w", err)
	}

	return nil
}
