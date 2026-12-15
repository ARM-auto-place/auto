package config

import (
	"testing"

	configLibs "github.com/ARM-auto-place/libs/pkg/config"
)

func TestPhotoKafkaProducerConfigSASL(t *testing.T) {
	for _, tt := range []struct {
		protocol  string
		mechanism string
	}{
		{configLibs.SecurityProtocolPlaintext, ""},
		{configLibs.SecurityProtocolSSL, ""},
		{configLibs.SecurityProtocolSASLPlaintext, configLibs.SASLMechanismSCRAMSHA256},
		{configLibs.SecurityProtocolSASLSSL, configLibs.SASLMechanismSCRAMSHA256},
	} {
		t.Run(tt.protocol, func(t *testing.T) {
			cfg := Config{PhotoKafka: configLibs.ProducerKafkaConfig{
				SecurityProtocol: tt.protocol,
				SASLMechanism:    configLibs.SASLMechanismSCRAMSHA256,
			}}
			if got := cfg.PhotoKafkaProducerConfig().SASLMechanism; got != tt.mechanism {
				t.Errorf("SASL mechanism = %q, want %q", got, tt.mechanism)
			}
		})
	}
}
