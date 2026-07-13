// Package litellm provides an implementation of the fantasy AI SDK for LiteLLM proxy.
//
// LiteLLM (https://litellm.ai) is an AI gateway that provides a unified
// OpenAI-compatible API for 100+ LLM providers including OpenAI, Anthropic,
// Google, Azure, AWS Bedrock, and more.
//
// This provider connects to a LiteLLM proxy server, enabling access to any
// model supported by LiteLLM through a single, consistent interface.
package litellm

import (
	"charm.land/fantasy"
	"charm.land/fantasy/providers/openai"
	"charm.land/fantasy/providers/openaicompat"
	"github.com/charmbracelet/openai-go/option"
)

type options struct {
	openaiOptions        []openai.Option
	languageModelOptions []openai.LanguageModelOption
	sdkOptions           []option.RequestOption
	objectMode           fantasy.ObjectMode
}

const (
	// DefaultURL is the default URL for the LiteLLM proxy.
	DefaultURL = "http://localhost:4000/v1"
	// Name is the name of the LiteLLM provider.
	Name = "litellm"
)

// Option defines a function that configures LiteLLM provider options.
type Option = func(*options)

// New creates a new LiteLLM provider with the given options.
func New(opts ...Option) (fantasy.Provider, error) {
	providerOptions := options{
		openaiOptions: []openai.Option{
			openai.WithName(Name),
			openai.WithBaseURL(DefaultURL),
		},
		languageModelOptions: []openai.LanguageModelOption{
			openai.WithLanguageModelPrepareCallFunc(openaicompat.PrepareCallFunc),
			openai.WithLanguageModelStreamExtraFunc(openaicompat.StreamExtraFunc),
			openai.WithLanguageModelExtraContentFunc(openaicompat.ExtraContentFunc),
			openai.WithLanguageModelToPromptFunc(openaicompat.ToPromptFunc),
		},
		objectMode: fantasy.ObjectModeTool,
	}
	for _, o := range opts {
		o(&providerOptions)
	}

	objectMode := providerOptions.objectMode
	if objectMode == fantasy.ObjectModeAuto || objectMode == fantasy.ObjectModeJSON {
		objectMode = fantasy.ObjectModeTool
	}

	providerOptions.openaiOptions = append(
		providerOptions.openaiOptions,
		openai.WithSDKOptions(providerOptions.sdkOptions...),
		openai.WithLanguageModelOptions(providerOptions.languageModelOptions...),
		openai.WithObjectMode(objectMode),
	)
	return openai.New(providerOptions.openaiOptions...)
}

// WithBaseURL sets the base URL for the LiteLLM proxy.
func WithBaseURL(url string) Option {
	return func(o *options) {
		o.openaiOptions = append(o.openaiOptions, openai.WithBaseURL(url))
	}
}

// WithAPIKey sets the API key for the LiteLLM proxy.
// This is the LiteLLM proxy master key or a virtual key,
// not the underlying provider's API key.
func WithAPIKey(apiKey string) Option {
	return func(o *options) {
		o.openaiOptions = append(o.openaiOptions, openai.WithAPIKey(apiKey))
	}
}

// WithName sets the name for the LiteLLM provider.
func WithName(name string) Option {
	return func(o *options) {
		o.openaiOptions = append(o.openaiOptions, openai.WithName(name))
	}
}

// WithHeaders sets the headers for the LiteLLM provider.
func WithHeaders(headers map[string]string) Option {
	return func(o *options) {
		o.openaiOptions = append(o.openaiOptions, openai.WithHeaders(headers))
	}
}

// WithHTTPClient sets the HTTP client for the LiteLLM provider.
func WithHTTPClient(client option.HTTPClient) Option {
	return func(o *options) {
		o.openaiOptions = append(o.openaiOptions, openai.WithHTTPClient(client))
	}
}

// WithSDKOptions sets the SDK options for the LiteLLM provider.
func WithSDKOptions(opts ...option.RequestOption) Option {
	return func(o *options) {
		o.sdkOptions = append(o.sdkOptions, opts...)
	}
}

// WithObjectMode sets the object generation mode for the LiteLLM provider.
// Supported modes: ObjectModeTool, ObjectModeText.
// ObjectModeAuto and ObjectModeJSON are automatically converted to ObjectModeTool.
func WithObjectMode(om fantasy.ObjectMode) Option {
	return func(o *options) {
		o.objectMode = om
	}
}

// WithUserAgent sets an explicit User-Agent header, overriding the default and any
// value set via WithHeaders.
func WithUserAgent(ua string) Option {
	return func(o *options) {
		o.openaiOptions = append(o.openaiOptions, openai.WithUserAgent(ua))
	}
}

// WithLanguageModelOptions appends language model options to the provider.
func WithLanguageModelOptions(opts ...openai.LanguageModelOption) Option {
	return func(o *options) {
		o.languageModelOptions = append(o.languageModelOptions, opts...)
	}
}
