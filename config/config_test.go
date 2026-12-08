package config

import (
	"testing"

	"github.com/stretchr/testify/suite"
)

type ConfigTestSuite struct {
	suite.Suite
}

const testSourceURLEncryptionKey = "1eb5b0e971ad7f45324c1bb15c947cb207c43152fa5c6c7f35c4f36e0c18e0f1"

func (s *ConfigTestSuite) SetupTest() {
	s.T().Setenv("IMGPROXY_KEY", "943b421c9eb07c830af81030552c86009268de4e532ba2ee2eab8247c6da0881")
	s.T().Setenv("IMGPROXY_SALT", "520f986b998545b4785e0defbc4f3c1203f22de2374a3d53cb7a7fe9fea309c5")
	s.T().Setenv("IMGPROXY_SOURCE_URL_ENCRYPTION_KEY", testSourceURLEncryptionKey)
}

func (s *ConfigTestSuite) TearDownSuite() {
	Reset()
}

func (s *ConfigTestSuite) TestSourceURLEncryptionKey() {
	s.Require().NoError(Configure())
	s.Require().Len(SourceURLEncryptionKey, 32)
}

func (s *ConfigTestSuite) TestSourceURLEncryptionKeyOfWrongLength() {
	s.T().Setenv("IMGPROXY_SOURCE_URL_ENCRYPTION_KEY", "abcd")

	s.Require().Error(Configure())
}

func (s *ConfigTestSuite) TestSourceURLEncryptionWithoutSignature() {
	s.T().Setenv("IMGPROXY_KEY", "")
	s.T().Setenv("IMGPROXY_SALT", "")

	s.Require().Error(Configure())
}

func (s *ConfigTestSuite) TestSourceURLEncryptionWithTrustedSignatures() {
	s.T().Setenv("IMGPROXY_TRUSTED_SIGNATURES", "sig1")

	s.Require().Error(Configure())
}

func (s *ConfigTestSuite) TestSourceURLEncryptionWithCanonicalHeader() {
	s.T().Setenv("IMGPROXY_SET_CANONICAL_HEADER", "true")

	s.Require().Error(Configure())
}

func TestConfig(t *testing.T) {
	suite.Run(t, new(ConfigTestSuite))
}
