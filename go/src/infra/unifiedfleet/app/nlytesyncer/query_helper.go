package nlytesyncer

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/url"

	"github.com/gogo/protobuf/jsonpb"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
)

// ToQuery serializes NlyteQueryParams to string type query params
func (p *NlyteQueryParams) ToQuery() string {
	output := &url.Values{}

	if p.Filter != "" {
		output.Add("$filter", p.Filter)
	}
	if p.Count {
		output.Add("$count", "true")
	} else {
		output.Add("$count", "false")
	}
	if p.Expand != "" {
		output.Add("$expand", p.Expand)
	}
	if p.Select != "" {
		output.Add("$select", p.Select)
	}
	if p.Search != "" {
		output.Add("$search", p.Search)
	}
	if p.Skip > 0 {
		output.Add("$skip", fmt.Sprintf("%v", p.Skip))
	}
	if p.PageSize == 0 {
		p.PageSize = 200
	}
	if p.PageSize != 200 {
		output.Add("page-size", fmt.Sprintf("%v", p.PageSize))
	}
	if p.Order != "" {
		output.Add("$orderby", p.Order)
	}

	return output.Encode()
}

// requestUrlTemplateByTarget creates template query url for the given target.
func requestUrlTemplateByTarget(ctx context.Context, target string) (string, error) {
	switch target {
	case "Assets":
		return nlyteURLTemplate + "/AssetsAndHosts?%s", nil
	case "LastUpdatedTime":
		return nlyteURLTemplate + "/%ss(%s)/RecordModifiedInfo?%s", nil
	default:
		err := errors.New("No matching target for nlyte request url template.")
		logging.Errorf(ctx, err.Error())
		return "", err
	}
}

// fetchByUrl fetches the response OData from the given url
func fetchByUrl(ctx context.Context, url string) (*OData, error) {
	var body OData
	data := new(bytes.Buffer)

	// TODO: issue Get request to Nlyte REST API after acquiring API key from @chanlon
	c := http.Client{}
	res, err := c.Get(url)
	if err != nil {
		err = errors.Annotate(err, "Error with http.Client Get").Err()
		logging.Errorf(ctx, err.Error())
		return nil, err
	}

	if _, err = data.ReadFrom(res.Body); err != nil {
		err = errors.Annotate(err, "Error with ReadFrom response body").Err()
		logging.Errorf(ctx, err.Error())
		return nil, err
	}

	if err = jsonpb.Unmarshal(data, &body); err != nil {
		err = errors.Annotate(err, "Error unmarshalling response body").Err()
		logging.Errorf(ctx, err.Error())
		return nil, err
	}

	if body.Count != 0 {
		return &body, nil
	}

	return nil, nil
}
