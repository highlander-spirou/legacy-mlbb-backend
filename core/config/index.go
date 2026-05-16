package config

import (
	"bufio"
	"os"
	"strconv"
	"strings"
	"sync"

	"mlbb_backend/core"

	"github.com/joho/godotenv"
	"github.com/rs/zerolog/log"
)

type Config struct {
	//DbPath                 string
	DbUser                 string
	DbPassword             string
	TournamentSchemaName   string
	ImgPath                string
	StaticPath             string
	AllowedOrigins         []string
	Port                   string
	APIKey                 string
	GameServerUrl          string
	JudgeId                string
	NetworkTimeout         int
	MinIntervalMs          float64
	MaxIntervalMs          float64
	BossSpawnPanelPosition string
	BossKillPanelPosition  string
}

var (
	instance *Config
	once     sync.Once
)

func GetConfig() *Config {
	once.Do(
		func() {
			instance = loadConfig()
		},
	)

	return instance
}

func loadConfig() *Config {
	env := os.Getenv("ENV")
	if env == "" {
		log.Debug().Msg("ENV not set, using development environment")
		env = "dev"
	}

	if env == "dev" {
		log.Debug().Msg("Development environment")
		if err := godotenv.Load(".env.local"); err != nil {
			log.Debug().Msg("⚠️ .env.local not found, fall back to .env for development environment")
			if err := godotenv.Load(); err != nil {
				log.Debug().Msg("Error loading .env file")
			}
		}
	} else {
		log.Debug().Msg("Production environment")
	}

	cfg := &Config{

		DbUser:                 os.Getenv("DB_USER"),
		DbPassword:             os.Getenv("DB_PASS"),
		TournamentSchemaName:   os.Getenv("TOURNAMENT_SCHEMA_NAME"),
		StaticPath:             os.Getenv("STATIC_PATH"),
		GameServerUrl:          os.Getenv("GAME_SERVER_URL"),
		Port:                   os.Getenv("PORT"),
		APIKey:                 os.Getenv("API_KEY"),
		JudgeId:                os.Getenv("JUDGE_ID"),
		ImgPath:                os.Getenv("IMG_PATH"),
		BossSpawnPanelPosition: os.Getenv("BOSS_SPAWN_PANEL_POSITION"),
		BossKillPanelPosition:  os.Getenv("BOSS_KILL_PANEL_POSITION"),
	}

	if cfg.APIKey == "" {
		log.Fatal().Msg("API key not set")
	}

	if cfg.DbUser == "" || cfg.DbPassword == "" || cfg.TournamentSchemaName == "" {
		log.Fatal().Msg("Database parameters not set properly")
	}

	if err := core.FolderExist(cfg.StaticPath); err != nil {
		log.Info().Msg("⚠️ Static path does not exist - server will not serve static files")
		cfg.StaticPath = ""
	}

	if cfg.GameServerUrl == "" {
		log.Fatal().Msg("BASE_URL not set")
	}

	if cfg.JudgeId == "" {
		log.Fatal().Msg("JUDGE_ID not set")
	}

	//if err := core.FolderExist(cfg.DbPath); err != nil {
	//	log.Fatal().Err(err).Msg("DB_PATH not exist")
	//}

	originsPath := os.Getenv("ORIGINS_PATH")

	if originsPath == "" {
		log.Fatal().Msg("ORIGINS_PATH not set")
	}

	if !core.FileExist(originsPath) {
		log.Fatal().Msg("ORIGINS_PATH not exist")
	}

	allowedOrigins, err := loadAllowedOrigins(originsPath)
	if err != nil {
		log.Fatal().Err(err).Msg("Error loading allowed origins")
	}

	cfg.AllowedOrigins = allowedOrigins

	if cfg.ImgPath == "" {
		log.Fatal().Msg("IMG_PATH not set")
	}

	if err := core.FolderExist(cfg.ImgPath); err != nil {
		log.Fatal().Err(err).Msg("IMG_PATH not exist")
	}

	timeout := os.Getenv("NETWORK_TIMEOUT_MS")

	if timeout == "" {
		log.Debug().Msg("NETWORK_TIMEOUT_MS not set, use default 5 seconds")
		cfg.NetworkTimeout = 5000
	} else {
		ms, err := strconv.Atoi(timeout)
		if err != nil {
			log.Fatal().Msgf("invalid NETWORK_TIMEOUT_MS value: %v", err)
		}
		cfg.NetworkTimeout = ms
	}

	maxInterval := os.Getenv("MAX_INTERVAL_MS")
	if maxInterval == "" {
		log.Debug().Msg("MAX_INTERVAL_MS not set, use default 1500ms")
		cfg.MaxIntervalMs = 1500.0
	} else {
		value, err := strconv.ParseFloat(maxInterval, 64)
		if err != nil {
			log.Fatal().Msgf("invalid MAX_INTERVAL_MS: %v", err)
		}
		cfg.MaxIntervalMs = value
	}

	minInterval := os.Getenv("MIN_INTERVAL_MS")
	if minInterval == "" {
		log.Debug().Msg("MIN_INTERVAL_MS not set, use default 50ms")
		cfg.MinIntervalMs = 50.0
	} else {
		value, err := strconv.ParseFloat(minInterval, 64)
		if err != nil {
			log.Fatal().Msgf("invalid MIN_INTERVAL_MS: %v", err)
		}
		cfg.MinIntervalMs = value
	}

	if cfg.Port == "" {
		log.Debug().Msg("PORT not set, using default port 4000")
		cfg.Port = "4000"
	}

	if cfg.BossSpawnPanelPosition == "" {
		log.Debug().Msg("BOSS_SPAWN_PANEL_POSITION not set")
		cfg.BossSpawnPanelPosition = "side"
	}

	if cfg.BossKillPanelPosition == "" {
		log.Debug().Msg("BOSS_KILL_PANEL_POSITION not set")
		cfg.BossSpawnPanelPosition = "side"
	}

	return cfg
}

func loadAllowedOrigins(filename string) ([]string, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var origins []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		origin := strings.TrimSpace(scanner.Text())
		if origin != "" && !strings.HasPrefix(origin, "#") {
			origins = append(origins, origin)
		}
	}
	return origins, scanner.Err()
}
