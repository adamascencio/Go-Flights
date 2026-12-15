package googleflights

import "net/url"

// URLOptions holds query parameters outside the TFS protobuf message.
type URLOptions struct {
	Language string
	Region   string
	Currency string
}

// BuildURL encodes the query and adds localization.
// It does not validate search settings or fetch results.
func BuildURL(query TFS, options URLOptions) (*url.URL, error) {
	return buildURL(baseURL, query, options)
}

func buildURL(base string, query TFS, options URLOptions) (*url.URL, error) {
	u, err := url.Parse(base + "/search")
	if err != nil {
		return nil, err
	}
	params := u.Query()
	params.Set("tfs", EncodeTFS(query))
	for key, value := range map[string]string{
		"hl": options.Language, "gl": options.Region,
		"curr": options.Currency,
	} {
		if value != "" {
			params.Set(key, value)
		}
	}
	u.RawQuery = params.Encode()
	return u, nil
}
