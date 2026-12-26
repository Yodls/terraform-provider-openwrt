package lucirpc

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"unicode"
)

// ErrSectionNotFound is returned by GetSection when the requested section does not exist.
var ErrSectionNotFound = errors.New("section not found")

const (
	humanReadableCheckPassword  = "check password"
	humanReadableCommitChanges  = "commit changes"
	humanReadableCreateSection  = "create section"
	humanReadableDeleteOption   = "delete option"
	humanReadableDeleteSection  = "delete section"
	humanReadableGetSection     = "get section"
	humanReadableLogin          = "login"
	humanReadableRenewInterface = "renew interface"
	humanReadableSetPassword    = "set password"
	humanReadableShowChanges    = "show changes"
	humanReadableUpdateSection  = "update section"

	methodChanges       = "changes"
	methodCheckPassword = "user.checkpasswd"
	methodCommit        = "commit"
	methodDelete        = "delete"
	methodExec          = "exec"
	methodGetAll        = "get_all"
	methodGetPassword   = "user.getpasswd"
	methodLogin         = "login"
	methodSection       = "section"
	methodSetPassword   = "user.setpasswd"
	methodTSet          = "tset"

	pathAuth = "/cgi-bin/luci/rpc/auth"
	pathSys  = "/cgi-bin/luci/rpc/sys"
	pathUCI  = "/cgi-bin/luci/rpc/uci"

	queryKeyAuth = "auth"
)

// interfaceNameRegexp restricts interface names to what is safe to use in a shell command,
// and to the maximum length of a Linux network device name.
var interfaceNameRegexp = regexp.MustCompile(`^[A-Za-z0-9_]{1,15}$`)

// echoOptionRegexp matches passwords LuCI cannot set.
// It uses `echo` to pass the password on, which treats these as options instead of printing them.
var echoOptionRegexp = regexp.MustCompile(`^-[neE]+$`)

// ValidatePassword checks whether LuCI is able to set the password.
func ValidatePassword(password string) error {
	switch {
	case password == "":
		return errors.New("the password must not be empty")

	case strings.IndexFunc(password, unicode.IsControl) != -1:
		return errors.New("the password must not contain line breaks or other control characters")

	case echoOptionRegexp.MatchString(password):
		return errors.New(`the password must not be "-" followed by only the letters "n", "e", and "E"`)

	default:
		return nil
	}
}

type Client struct {
	jsonRPCClientSys jsonRPCClient
	jsonRPCClientUCI jsonRPCClient
}

// CheckPassword reports whether the user has exactly this password.
//
// Logging in is not enough to find out:
// OpenWrt accepts any password as long as the user does not have one.
func (c *Client) CheckPassword(
	ctx context.Context,
	username string,
	password string,
) (bool, error) {
	marshalledUsername, err := json.Marshal(username)
	if err != nil {
		return false, fmt.Errorf("unable to serialize username for %s: %w", humanReadableCheckPassword, err)
	}

	marshalledPassword, err := json.Marshal(password)
	if err != nil {
		return false, fmt.Errorf("unable to serialize password for %s: %w", humanReadableCheckPassword, err)
	}

	// The result is `null` if the user does not have a password.
	responseBody, err := c.jsonRPCClientSys.Invoke(
		ctx,
		humanReadableCheckPassword,
		jsonRPCRequestBody{
			Method: methodGetPassword,
			Params: []json.RawMessage{
				marshalledUsername,
			},
		},
	)
	if err != nil {
		return false, fmt.Errorf("unable to %s: %w", humanReadableCheckPassword, err)
	}

	if responseBody == nil {
		return false, nil
	}

	// The result is `true` if the password matches, and `null` if it does not.
	responseBody, err = c.jsonRPCClientSys.Invoke(
		ctx,
		humanReadableCheckPassword,
		jsonRPCRequestBody{
			Method: methodCheckPassword,
			Params: []json.RawMessage{
				marshalledUsername,
				marshalledPassword,
			},
		},
	)
	if err != nil {
		return false, fmt.Errorf("unable to %s: %w", humanReadableCheckPassword, err)
	}

	if responseBody == nil {
		return false, nil
	}

	var matches bool
	err = json.Unmarshal(*responseBody, &matches)
	if err != nil {
		return false, fmt.Errorf("unable to parse %s response: %w", humanReadableCheckPassword, err)
	}

	return matches, nil
}

func (c *Client) CommitChanges(
	ctx context.Context,
	config string,
) (bool, error) {
	marshalledConfig, err := json.Marshal(config)
	if err != nil {
		return false, fmt.Errorf("unable to serialize config %q for %s: %w", config, humanReadableCommitChanges, err)
	}

	requestBody := jsonRPCRequestBody{
		Method: methodCommit,
		Params: []json.RawMessage{
			marshalledConfig,
		},
	}
	responseBody, err := c.jsonRPCClientUCI.Invoke(
		ctx,
		humanReadableCommitChanges,
		requestBody,
	)
	if err != nil {
		return false, fmt.Errorf("unable to %s: %w", humanReadableCommitChanges, err)
	}

	// The result can be `true` to indicate success,
	// or `null` to indicate failure.
	var result bool
	if responseBody == nil {
		return false, nil
	}

	err = json.Unmarshal(*responseBody, &result)
	if err != nil {
		return false, fmt.Errorf("unable to parse %s response: %w", humanReadableCommitChanges, err)
	}

	return result, nil
}

func (c *Client) CreateSection(
	ctx context.Context,
	config string,
	sectionType string,
	section string,
	options Options,
) (bool, error) {
	marshalledConfig, err := json.Marshal(config)
	if err != nil {
		return false, fmt.Errorf("unable to serialize config %q for %s: %w", config, humanReadableCreateSection, err)
	}

	marshalledSectionType, err := json.Marshal(sectionType)
	if err != nil {
		return false, fmt.Errorf("unable to serialize sectionType %q for %s: %w", sectionType, humanReadableCreateSection, err)
	}

	marshalledSection, err := json.Marshal(section)
	if err != nil {
		return false, fmt.Errorf("unable to serialize section %q for %s: %w", section, humanReadableCreateSection, err)
	}

	marshalledOptions, err := json.Marshal(options)
	if err != nil {
		return false, fmt.Errorf("unable to serialize options %q for %s: %w", options, humanReadableCreateSection, err)
	}

	requestBody := jsonRPCRequestBody{
		Method: methodSection,
		Params: []json.RawMessage{
			marshalledConfig,
			marshalledSectionType,
			marshalledSection,
			marshalledOptions,
		},
	}
	responseBody, err := c.jsonRPCClientUCI.Invoke(
		ctx,
		humanReadableCreateSection,
		requestBody,
	)
	if err != nil {
		return false, fmt.Errorf("unable to %s: %w", humanReadableCreateSection, err)
	}

	// The result can be `true` to indicate success,
	// or `null` to indicate failure.
	var result bool
	if responseBody == nil {
		return false, nil
	}

	err = json.Unmarshal(*responseBody, &result)
	if err != nil {
		return false, fmt.Errorf("unable to parse %s response: %w", humanReadableCreateSection, err)
	}

	if !result {
		return false, fmt.Errorf("unable to %s: it is not clear why this happened", humanReadableCreateSection)
	}

	result, err = c.CommitChanges(
		ctx,
		config,
	)
	if err != nil {
		return false, fmt.Errorf("was able to %s, but could not %s: %w", humanReadableCreateSection, humanReadableCommitChanges, err)
	}

	return result, nil
}

// DeleteOption removes a single option from a section.
//
// The change is only staged.
// It must be followed by a call that commits, e.g. [Client.UpdateSection] or [Client.CommitChanges].
func (c *Client) DeleteOption(
	ctx context.Context,
	config string,
	section string,
	option string,
) error {
	params := []json.RawMessage{}
	for _, param := range []string{config, section, option} {
		marshalledParam, err := json.Marshal(param)
		if err != nil {
			return fmt.Errorf("unable to serialize %q for %s: %w", param, humanReadableDeleteOption, err)
		}

		params = append(params, marshalledParam)
	}

	responseBody, err := c.jsonRPCClientUCI.Invoke(
		ctx,
		humanReadableDeleteOption,
		jsonRPCRequestBody{
			Method: methodDelete,
			Params: params,
		},
	)
	if err != nil {
		return fmt.Errorf("unable to %s: %w", humanReadableDeleteOption, err)
	}

	// The result can be `true` to indicate success,
	// or something else to indicate failure.
	var result bool
	if responseBody != nil {
		err = json.Unmarshal(*responseBody, &result)
		if err != nil {
			return fmt.Errorf("unable to parse %s response: %w", humanReadableDeleteOption, err)
		}
	}

	if !result {
		return fmt.Errorf("unable to %s %s.%s.%s", humanReadableDeleteOption, config, section, option)
	}

	return nil
}

func (c *Client) DeleteSection(
	ctx context.Context,
	config string,
	section string,
) (bool, error) {
	marshalledConfig, err := json.Marshal(config)
	if err != nil {
		return false, fmt.Errorf("unable to serialize config %q for %s: %w", config, humanReadableDeleteSection, err)
	}

	marshalledSection, err := json.Marshal(section)
	if err != nil {
		return false, fmt.Errorf("unable to serialize section %q for %s: %w", section, humanReadableDeleteSection, err)
	}

	requestBody := jsonRPCRequestBody{
		Method: methodDelete,
		Params: []json.RawMessage{
			marshalledConfig,
			marshalledSection,
		},
	}
	responseBody, err := c.jsonRPCClientUCI.Invoke(
		ctx,
		humanReadableDeleteSection,
		requestBody,
	)
	if err != nil {
		return false, fmt.Errorf("unable to %s: %w", humanReadableDeleteSection, err)
	}

	// The result can be `true` to indicate success,
	// or `null` to indicate failure.
	var result bool
	if responseBody == nil {
		return false, nil
	}

	err = json.Unmarshal(*responseBody, &result)
	if err != nil {
		return false, fmt.Errorf("unable to parse %s response: %w", humanReadableDeleteSection, err)
	}

	if !result {
		return false, fmt.Errorf("unable to %s: it is not clear why this happened", humanReadableDeleteSection)
	}

	result, err = c.CommitChanges(
		ctx,
		config,
	)
	if err != nil {
		return false, fmt.Errorf("was able to %s, but could not %s: %w", humanReadableDeleteSection, humanReadableCommitChanges, err)
	}

	return result, nil
}

func (c *Client) GetSection(
	ctx context.Context,
	config string,
	section string,
) (Options, error) {
	marshalledConfig, err := json.Marshal(config)
	if err != nil {
		return nil, fmt.Errorf("unable to serialize config %q for %s: %w", config, humanReadableGetSection, err)
	}

	marshalledSection, err := json.Marshal(section)
	if err != nil {
		return nil, fmt.Errorf("unable to serialize section %q for %s: %w", section, humanReadableGetSection, err)
	}

	requestBody := jsonRPCRequestBody{
		Method: methodGetAll,
		Params: []json.RawMessage{
			marshalledConfig,
			marshalledSection,
		},
	}
	responseBody, err := c.jsonRPCClientUCI.Invoke(
		ctx,
		humanReadableGetSection,
		requestBody,
	)
	if err != nil {
		return nil, fmt.Errorf("unable to %s: %w", humanReadableGetSection, err)
	}

	if responseBody == nil {
		return nil, fmt.Errorf("%w: %s.%s", ErrSectionNotFound, config, section)
	}

	// Depending on the `config` and `section`,
	// this method can return a response that is an array instead of an object.
	// We have to handle that case as well.
	var unknownResult any
	err = json.Unmarshal(*responseBody, &unknownResult)
	if err != nil {
		return nil, fmt.Errorf("unable to determine type of %s response: %w", humanReadableGetSection, err)
	}

	_, ok := unknownResult.([]any)
	if ok {
		return nil, fmt.Errorf("incorrect config (%q) and/or section (%q): result from LuCI: %s", config, section, *responseBody)
	}

	var result Options
	err = json.Unmarshal(*responseBody, &result)
	if err != nil {
		return nil, fmt.Errorf("unable to parse %s response: %w", humanReadableGetSection, err)
	}

	return result, nil
}

// RenewInterface asks netifd to renew an interface.
//
// Some protocols (e.g. WireGuard) keep part of their configuration in sections netifd does not watch.
// Changes to those sections only take effect once the interface is renewed.
//
// It is not an error if netifd does not know about the interface (yet).
// The interface reads its whole configuration when it is brought up.
func (c *Client) RenewInterface(
	ctx context.Context,
	name string,
) error {
	// The name ends up in a shell command, so it has to be checked first.
	if !interfaceNameRegexp.MatchString(name) {
		return fmt.Errorf("unable to %s: invalid interface name %q", humanReadableRenewInterface, name)
	}

	command := fmt.Sprintf("ubus call network.interface.%s renew 2>&1; echo exit=$?", name)
	marshalledCommand, err := json.Marshal(command)
	if err != nil {
		return fmt.Errorf("unable to serialize command for %s: %w", humanReadableRenewInterface, err)
	}

	responseBody, err := c.jsonRPCClientSys.InvokeNotNull(
		ctx,
		humanReadableRenewInterface,
		jsonRPCRequestBody{
			Method: methodExec,
			Params: []json.RawMessage{
				marshalledCommand,
			},
		},
	)
	if err != nil {
		return fmt.Errorf("unable to %s %q: %w", humanReadableRenewInterface, name, err)
	}

	var output string
	err = json.Unmarshal(responseBody, &output)
	if err != nil {
		return fmt.Errorf("unable to parse %s response: %w", humanReadableRenewInterface, err)
	}

	output = strings.TrimSpace(output)
	switch {
	case strings.HasSuffix(output, "exit=0"):
		return nil

	// This is `UBUS_STATUS_NOT_FOUND`.
	case strings.HasSuffix(output, "exit=4"):
		return nil

	default:
		return fmt.Errorf("unable to %s %q: %s", humanReadableRenewInterface, name, output)
	}
}

// SetPassword changes the password of the user,
// and makes sure the new password is the one that was asked for.
func (c *Client) SetPassword(
	ctx context.Context,
	username string,
	password string,
) error {
	err := ValidatePassword(password)
	if err != nil {
		return fmt.Errorf("unable to %s: %w", humanReadableSetPassword, err)
	}

	marshalledUsername, err := json.Marshal(username)
	if err != nil {
		return fmt.Errorf("unable to serialize username for %s: %w", humanReadableSetPassword, err)
	}

	marshalledPassword, err := json.Marshal(password)
	if err != nil {
		return fmt.Errorf("unable to serialize password for %s: %w", humanReadableSetPassword, err)
	}

	responseBody, err := c.jsonRPCClientSys.InvokeNotNull(
		ctx,
		humanReadableSetPassword,
		jsonRPCRequestBody{
			Method: methodSetPassword,
			Params: []json.RawMessage{
				marshalledUsername,
				marshalledPassword,
			},
		},
	)
	if err != nil {
		return fmt.Errorf("unable to %s: %w", humanReadableSetPassword, err)
	}

	var exitCode int
	err = json.Unmarshal(responseBody, &exitCode)
	if err != nil {
		return fmt.Errorf("unable to parse %s response: %w", humanReadableSetPassword, err)
	}

	if exitCode != 0 {
		return fmt.Errorf("unable to %s: passwd failed with status %d", humanReadableSetPassword, exitCode)
	}

	matches, err := c.CheckPassword(ctx, username, password)
	if err != nil {
		return fmt.Errorf("was able to %s, but could not verify it: %w", humanReadableSetPassword, err)
	}

	if !matches {
		return fmt.Errorf("unable to %s: the device does not accept the new password", humanReadableSetPassword)
	}

	return nil
}

func (c *Client) ShowChanges(
	ctx context.Context,
	config string,
) ([][]string, error) {
	marshalledConfig, err := json.Marshal(config)
	if err != nil {
		return nil, fmt.Errorf("unable to serialize config %q for %s: %w", config, humanReadableShowChanges, err)
	}

	requestBody := jsonRPCRequestBody{
		Method: methodChanges,
		Params: []json.RawMessage{
			marshalledConfig,
		},
	}
	responseBody, err := c.jsonRPCClientUCI.Invoke(
		ctx,
		humanReadableShowChanges,
		requestBody,
	)
	if err != nil {
		return nil, fmt.Errorf("unable to %s: %w", humanReadableShowChanges, err)
	}

	result := [][]string{}
	if responseBody == nil {
		return result, nil
	}

	err = json.Unmarshal(*responseBody, &result)
	if err != nil {
		return nil, fmt.Errorf("unable to parse %s response: %w", humanReadableShowChanges, err)
	}

	return result, nil
}

func (c *Client) UpdateSection(
	ctx context.Context,
	config string,
	section string,
	options Options,
) (bool, error) {
	marshalledConfig, err := json.Marshal(config)
	if err != nil {
		return false, fmt.Errorf("unable to serialize config %q for %s: %w", config, humanReadableUpdateSection, err)
	}

	marshalledSection, err := json.Marshal(section)
	if err != nil {
		return false, fmt.Errorf("unable to serialize section %q for %s: %w", section, humanReadableUpdateSection, err)
	}

	marshalledOptions, err := json.Marshal(options)
	if err != nil {
		return false, fmt.Errorf("unable to serialize options %q for %s: %w", options, humanReadableCreateSection, err)
	}

	requestBody := jsonRPCRequestBody{
		Method: methodTSet,
		Params: []json.RawMessage{
			marshalledConfig,
			marshalledSection,
			marshalledOptions,
		},
	}
	responseBody, err := c.jsonRPCClientUCI.Invoke(
		ctx,
		humanReadableUpdateSection,
		requestBody,
	)
	if err != nil {
		return false, fmt.Errorf("unable to %s: %w", humanReadableUpdateSection, err)
	}

	// The result can be `true` to indicate success,
	// or `null` to indicate failure.
	var result bool
	if responseBody == nil {
		return false, nil
	}

	err = json.Unmarshal(*responseBody, &result)
	if err != nil {
		return false, fmt.Errorf("unable to parse %s response: %w", humanReadableUpdateSection, err)
	}

	if !result {
		return false, fmt.Errorf("unable to %s: it is not clear why this happened", humanReadableUpdateSection)
	}

	result, err = c.CommitChanges(
		ctx,
		config,
	)
	if err != nil {
		return false, fmt.Errorf("was able to %s, but could not %s: %w", humanReadableUpdateSection, humanReadableCommitChanges, err)
	}

	return result, nil
}

func NewClient(
	ctx context.Context,
	scheme string,
	hostname string,
	port uint16,
	username string,
	password string,
) (*Client, error) {
	host := hostname
	if port != 0 {
		host = fmt.Sprintf("%s:%d", host, port)
	}

	address := url.URL{
		Host:   host,
		Path:   pathAuth,
		Scheme: scheme,
	}
	httpClient := &http.Client{}
	marshalledUsername, err := json.Marshal(username)
	if err != nil {
		return nil, fmt.Errorf("unable to serialize username for %s: %w", humanReadableLogin, err)
	}

	marshalledPassword, err := json.Marshal(password)
	if err != nil {
		return nil, fmt.Errorf("unable to serialize password for %s: %w", humanReadableLogin, err)
	}

	requestBody := jsonRPCRequestBody{
		Method: methodLogin,
		Params: []json.RawMessage{
			marshalledUsername,
			marshalledPassword,
		},
	}
	jsonRPCClient := jsonRPCNewClient(
		*httpClient,
		address,
	)
	responseBody, err := jsonRPCClient.InvokeNotNull(
		ctx,
		humanReadableLogin,
		requestBody,
	)
	if err != nil {
		return nil, fmt.Errorf("unable to %s: %w", humanReadableLogin, err)
	}

	var authToken string
	err = json.Unmarshal(responseBody, &authToken)
	if err != nil {
		return nil, fmt.Errorf("unable to parse %s response: %w", humanReadableLogin, err)
	}

	query := url.Values{}
	query.Add(queryKeyAuth, authToken)
	addressUCI := url.URL{
		Host:     host,
		Path:     pathUCI,
		RawQuery: query.Encode(),
		Scheme:   scheme,
	}
	jsonRPCClientUCI := jsonRPCNewClient(
		*httpClient,
		addressUCI,
	)
	addressSys := url.URL{
		Host:     host,
		Path:     pathSys,
		RawQuery: query.Encode(),
		Scheme:   scheme,
	}
	jsonRPCClientSys := jsonRPCNewClient(
		*httpClient,
		addressSys,
	)
	client := &Client{
		jsonRPCClientSys: jsonRPCClientSys,
		jsonRPCClientUCI: jsonRPCClientUCI,
	}
	return client, nil
}

type jsonRPCClient struct {
	address url.URL
	client  http.Client
}

func (c jsonRPCClient) InvokeNotNull(
	ctx context.Context,
	humanReadableMethod string,
	requestBody jsonRPCRequestBody,
) (json.RawMessage, error) {
	result, err := c.Invoke(
		ctx,
		humanReadableMethod,
		requestBody,
	)
	if err != nil {
		return json.RawMessage{}, err
	}

	if result == nil {
		return nil, fmt.Errorf("invalid %s response: expected either an error or a result, got neither", humanReadableMethod)
	}

	return *result, nil
}

func (c jsonRPCClient) Invoke(
	ctx context.Context,
	humanReadableMethod string,
	requestBody jsonRPCRequestBody,
) (*json.RawMessage, error) {
	buffer := bytes.Buffer{}
	encoder := json.NewEncoder(&buffer)
	err := encoder.Encode(requestBody)
	if err != nil {
		return nil, fmt.Errorf("problem encoding %s request: %w", humanReadableMethod, err)
	}

	request, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		c.address.String(),
		&buffer,
	)
	if err != nil {
		return nil, fmt.Errorf("problem creating %s request: %w", humanReadableMethod, err)
	}

	response, err := c.client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("problem sending request to %s: %w", humanReadableMethod, err)
	}

	defer response.Body.Close()
	if response.StatusCode != 200 {
		return nil, fmt.Errorf("expected %s to respond with a 200: got %s", humanReadableMethod, response.Status)
	}

	var responseBody jsonRPCResponseBody
	decoder := json.NewDecoder(response.Body)
	err = decoder.Decode(&responseBody)
	if err != nil {
		return nil, fmt.Errorf("unable to parse %s response: %w", humanReadableMethod, err)
	}

	if responseBody.Error != nil {
		return nil, fmt.Errorf("%s error: %s", humanReadableMethod, *responseBody.Error)
	}

	return responseBody.Result, nil
}

func jsonRPCNewClient(
	httpClient http.Client,
	address url.URL,
) jsonRPCClient {
	return jsonRPCClient{
		address: address,
		client:  httpClient,
	}
}

type jsonRPCRequestBody struct {
	Method string            `json:"method"`
	Params []json.RawMessage `json:"params"`
}

type jsonRPCResponseBody struct {
	Error  *string          `json:"error"`
	Result *json.RawMessage `json:"result"`
}
