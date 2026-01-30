package sheets

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/taylorwilsdon/google-workspace-mcp-go/pkg/auth"
	"google.golang.org/api/drive/v3"
	"google.golang.org/api/option"
	"google.golang.org/api/sheets/v4"
)

func Register(s *mcp.Server, authenticator *auth.Authenticator) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "list_spreadsheets",
		Description: "Lists spreadsheets from Google Drive that the user has access to.",
	}, ListSpreadsheets(authenticator))

	mcp.AddTool(s, &mcp.Tool{
		Name:        "read_sheet_values",
		Description: "Reads values from a specific range in a Google Sheet.",
	}, ReadSheetValues(authenticator))

	mcp.AddTool(s, &mcp.Tool{
		Name:        "modify_sheet_values",
		Description: "Modifies values in a specific range of a Google Sheet - can write, update, or clear values.",
	}, ModifySheetValues(authenticator))

	mcp.AddTool(s, &mcp.Tool{
		Name:        "create_spreadsheet",
		Description: "Creates a new Google Spreadsheet.",
	}, CreateSpreadsheet(authenticator))

	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_spreadsheet_info",
		Description: "Gets information about a specific spreadsheet including its sheets.",
	}, GetSpreadsheetInfo(authenticator))

	mcp.AddTool(s, &mcp.Tool{
		Name:        "create_sheet",
		Description: "Creates a new sheet within an existing spreadsheet.",
	}, CreateSheet(authenticator))
}

func NewToolResultText(text string) *mcp.CallToolResult {
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: text},
		},
	}
}

type ListSpreadsheetsInput struct {
	UserGoogleEmail string `json:"user_google_email" jsonschema:"The user's Google email address. Required."`
	MaxResults      int    `json:"max_results,omitempty" jsonschema:"Maximum number of spreadsheets to return. Defaults to 25."`
}

func ListSpreadsheets(authenticator *auth.Authenticator) func(context.Context, *mcp.CallToolRequest, ListSpreadsheetsInput) (*mcp.CallToolResult, struct{}, error) {
	return func(ctx context.Context, req *mcp.CallToolRequest, args ListSpreadsheetsInput) (*mcp.CallToolResult, struct{}, error) {
		client, err := authenticator.GetClient(ctx, args.UserGoogleEmail)
		if err != nil {
			if err.Error() == "authentication required" {
				msg := authenticator.StartAuthFlow("Google Sheets", args.UserGoogleEmail)
				return NewToolResultText(msg), struct{}{}, nil
			}
			return nil, struct{}{}, err
		}

		driveSrv, err := drive.NewService(ctx, option.WithHTTPClient(client))
		if err != nil {
			return nil, struct{}{}, err
		}

		maxResults := int64(25)
		if args.MaxResults > 0 {
			maxResults = int64(args.MaxResults)
		}

		list, err := driveSrv.Files.List().
			Q("mimeType='application/vnd.google-apps.spreadsheet'").
			PageSize(maxResults).
			Fields("files(id,name,modifiedTime,webViewLink)").
			OrderBy("modifiedTime desc").
			SupportsAllDrives(true).
			IncludeItemsFromAllDrives(true).
			Do()
		if err != nil {
			return nil, struct{}{}, err
		}

		if len(list.Files) == 0 {
			return NewToolResultText(fmt.Sprintf("No spreadsheets found for %s.", args.UserGoogleEmail)), struct{}{}, nil
		}

		var sb strings.Builder
		sb.WriteString(fmt.Sprintf("Successfully listed %d spreadsheets for %s:\n", len(list.Files), args.UserGoogleEmail))
		for _, f := range list.Files {
			sb.WriteString(fmt.Sprintf("- %q (ID: %s) | Modified: %s | Link: %s\n", f.Name, f.Id, f.ModifiedTime, f.WebViewLink))
		}

		return NewToolResultText(sb.String()), struct{}{}, nil
	}
}

type ReadSheetValuesInput struct {
	UserGoogleEmail string `json:"user_google_email" jsonschema:"The user's Google email address. Required."`
	SpreadsheetID   string `json:"spreadsheet_id" jsonschema:"The ID of the spreadsheet. Required."`
	RangeName       string `json:"range_name,omitempty" jsonschema:"The range to read (e.g., 'Sheet1!A1:D10'). Defaults to 'A1:Z1000'."`
}

func ReadSheetValues(authenticator *auth.Authenticator) func(context.Context, *mcp.CallToolRequest, ReadSheetValuesInput) (*mcp.CallToolResult, struct{}, error) {
	return func(ctx context.Context, req *mcp.CallToolRequest, args ReadSheetValuesInput) (*mcp.CallToolResult, struct{}, error) {
		client, err := authenticator.GetClient(ctx, args.UserGoogleEmail)
		if err != nil {
			if err.Error() == "authentication required" {
				msg := authenticator.StartAuthFlow("Google Sheets", args.UserGoogleEmail)
				return NewToolResultText(msg), struct{}{}, nil
			}
			return nil, struct{}{}, err
		}

		sheetsSrv, err := sheets.NewService(ctx, option.WithHTTPClient(client))
		if err != nil {
			return nil, struct{}{}, err
		}

		rangeName := args.RangeName
		if rangeName == "" {
			rangeName = "A1:Z1000"
		}

		resp, err := sheetsSrv.Spreadsheets.Values.Get(args.SpreadsheetID, rangeName).Do()
		if err != nil {
			return nil, struct{}{}, err
		}

		if len(resp.Values) == 0 {
			return NewToolResultText(fmt.Sprintf("No data found in range '%s'.", rangeName)), struct{}{}, nil
		}

		var sb strings.Builder
		sb.WriteString(fmt.Sprintf("Successfully read %d rows from range '%s' in spreadsheet %s:\n", len(resp.Values), rangeName, args.SpreadsheetID))

		count := 0
		for i, row := range resp.Values {
			count++
			if count > 50 {
				sb.WriteString(fmt.Sprintf("\n... and %d more rows", len(resp.Values)-50))
				break
			}

			// Format row
			rowStr := make([]string, len(row))
			for j, cell := range row {
				rowStr[j] = fmt.Sprintf("%v", cell)
			}
			sb.WriteString(fmt.Sprintf("Row %2d: [%s]\n", i+1, strings.Join(rowStr, ", ")))
		}

		return NewToolResultText(sb.String()), struct{}{}, nil
	}
}

type ModifySheetValuesInput struct {
	UserGoogleEmail  string `json:"user_google_email" jsonschema:"The user's Google email address. Required."`
	SpreadsheetID    string `json:"spreadsheet_id" jsonschema:"The ID of the spreadsheet. Required."`
	RangeName        string `json:"range_name" jsonschema:"The range to modify."`
	Values           string `json:"values,omitempty" jsonschema:"JSON string of 2D array of values to write/update."`
	ValueInputOption string `json:"value_input_option,omitempty" jsonschema:"How to interpret input values ('RAW' or 'USER_ENTERED'). Defaults to 'USER_ENTERED'."`
	ClearValues      bool   `json:"clear_values,omitempty" jsonschema:"If True, clears the range instead of writing values."`
}

func ModifySheetValues(authenticator *auth.Authenticator) func(context.Context, *mcp.CallToolRequest, ModifySheetValuesInput) (*mcp.CallToolResult, struct{}, error) {
	return func(ctx context.Context, req *mcp.CallToolRequest, args ModifySheetValuesInput) (*mcp.CallToolResult, struct{}, error) {
		client, err := authenticator.GetClient(ctx, args.UserGoogleEmail)
		if err != nil {
			if err.Error() == "authentication required" {
				msg := authenticator.StartAuthFlow("Google Sheets", args.UserGoogleEmail)
				return NewToolResultText(msg), struct{}{}, nil
			}
			return nil, struct{}{}, err
		}

		sheetsSrv, err := sheets.NewService(ctx, option.WithHTTPClient(client))
		if err != nil {
			return nil, struct{}{}, err
		}

		if args.ClearValues {
			_, err := sheetsSrv.Spreadsheets.Values.Clear(args.SpreadsheetID, args.RangeName, &sheets.ClearValuesRequest{}).Do()
			if err != nil {
				return nil, struct{}{}, err
			}
			return NewToolResultText(fmt.Sprintf("Successfully cleared range '%s'.", args.RangeName)), struct{}{}, nil
		}

		if args.Values == "" {
			return nil, struct{}{}, fmt.Errorf("values must be provided unless clear_values is true")
		}

		var values [][]interface{}
		if err := json.Unmarshal([]byte(args.Values), &values); err != nil {
			return nil, struct{}{}, fmt.Errorf("invalid values JSON: %v", err)
		}

		inputOption := args.ValueInputOption
		if inputOption == "" {
			inputOption = "USER_ENTERED"
		}

		vr := &sheets.ValueRange{
			Values: values,
		}

		resp, err := sheetsSrv.Spreadsheets.Values.Update(args.SpreadsheetID, args.RangeName, vr).ValueInputOption(inputOption).Do()
		if err != nil {
			return nil, struct{}{}, err
		}

		return NewToolResultText(fmt.Sprintf("Successfully updated range '%s'. Updated: %d cells, %d rows, %d columns.",
			resp.UpdatedRange, resp.UpdatedCells, resp.UpdatedRows, resp.UpdatedColumns)), struct{}{}, nil
	}
}

type CreateSpreadsheetInput struct {
	UserGoogleEmail string   `json:"user_google_email" jsonschema:"The user's Google email address. Required."`
	Title           string   `json:"title" jsonschema:"The title of the new spreadsheet."`
	SheetNames      []string `json:"sheet_names,omitempty" jsonschema:"List of sheet names to create."`
}

func CreateSpreadsheet(authenticator *auth.Authenticator) func(context.Context, *mcp.CallToolRequest, CreateSpreadsheetInput) (*mcp.CallToolResult, struct{}, error) {
	return func(ctx context.Context, req *mcp.CallToolRequest, args CreateSpreadsheetInput) (*mcp.CallToolResult, struct{}, error) {
		client, err := authenticator.GetClient(ctx, args.UserGoogleEmail)
		if err != nil {
			if err.Error() == "authentication required" {
				msg := authenticator.StartAuthFlow("Google Sheets", args.UserGoogleEmail)
				return NewToolResultText(msg), struct{}{}, nil
			}
			return nil, struct{}{}, err
		}

		sheetsSrv, err := sheets.NewService(ctx, option.WithHTTPClient(client))
		if err != nil {
			return nil, struct{}{}, err
		}

		sp := &sheets.Spreadsheet{
			Properties: &sheets.SpreadsheetProperties{
				Title: args.Title,
			},
		}

		if len(args.SheetNames) > 0 {
			var sheetsList []*sheets.Sheet
			for _, name := range args.SheetNames {
				sheetsList = append(sheetsList, &sheets.Sheet{
					Properties: &sheets.SheetProperties{
						Title: name,
					},
				})
			}
			sp.Sheets = sheetsList
		}

		created, err := sheetsSrv.Spreadsheets.Create(sp).Do()
		if err != nil {
			return nil, struct{}{}, err
		}

		return NewToolResultText(fmt.Sprintf("Successfully created spreadsheet '%s' (ID: %s). URL: %s",
			created.Properties.Title, created.SpreadsheetId, created.SpreadsheetUrl)), struct{}{}, nil
	}
}

type GetSpreadsheetInfoInput struct {
	UserGoogleEmail string `json:"user_google_email" jsonschema:"The user's Google email address. Required."`
	SpreadsheetID   string `json:"spreadsheet_id" jsonschema:"The ID of the spreadsheet."`
}

func GetSpreadsheetInfo(authenticator *auth.Authenticator) func(context.Context, *mcp.CallToolRequest, GetSpreadsheetInfoInput) (*mcp.CallToolResult, struct{}, error) {
	return func(ctx context.Context, req *mcp.CallToolRequest, args GetSpreadsheetInfoInput) (*mcp.CallToolResult, struct{}, error) {
		client, err := authenticator.GetClient(ctx, args.UserGoogleEmail)
		if err != nil {
			if err.Error() == "authentication required" {
				msg := authenticator.StartAuthFlow("Google Sheets", args.UserGoogleEmail)
				return NewToolResultText(msg), struct{}{}, nil
			}
			return nil, struct{}{}, err
		}

		sheetsSrv, err := sheets.NewService(ctx, option.WithHTTPClient(client))
		if err != nil {
			return nil, struct{}{}, err
		}

		sp, err := sheetsSrv.Spreadsheets.Get(args.SpreadsheetID).Do()
		if err != nil {
			return nil, struct{}{}, err
		}

		var sb strings.Builder
		sb.WriteString(fmt.Sprintf("Spreadsheet: %q (ID: %s) | Locale: %s\n", sp.Properties.Title, sp.SpreadsheetId, sp.Properties.Locale))
		sb.WriteString(fmt.Sprintf("Sheets (%d):\n", len(sp.Sheets)))

		for _, sheet := range sp.Sheets {
			sb.WriteString(fmt.Sprintf("  - %q (ID: %d) | Size: %dx%d\n",
				sheet.Properties.Title, sheet.Properties.SheetId,
				sheet.Properties.GridProperties.RowCount, sheet.Properties.GridProperties.ColumnCount))
		}

		return NewToolResultText(sb.String()), struct{}{}, nil
	}
}

type CreateSheetInput struct {
	UserGoogleEmail string `json:"user_google_email" jsonschema:"The user's Google email address. Required."`
	SpreadsheetID   string `json:"spreadsheet_id" jsonschema:"The ID of the spreadsheet."`
	SheetName       string `json:"sheet_name" jsonschema:"The name of the new sheet."`
}

func CreateSheet(authenticator *auth.Authenticator) func(context.Context, *mcp.CallToolRequest, CreateSheetInput) (*mcp.CallToolResult, struct{}, error) {
	return func(ctx context.Context, req *mcp.CallToolRequest, args CreateSheetInput) (*mcp.CallToolResult, struct{}, error) {
		client, err := authenticator.GetClient(ctx, args.UserGoogleEmail)
		if err != nil {
			if err.Error() == "authentication required" {
				msg := authenticator.StartAuthFlow("Google Sheets", args.UserGoogleEmail)
				return NewToolResultText(msg), struct{}{}, nil
			}
			return nil, struct{}{}, err
		}

		sheetsSrv, err := sheets.NewService(ctx, option.WithHTTPClient(client))
		if err != nil {
			return nil, struct{}{}, err
		}

		reqBody := &sheets.BatchUpdateSpreadsheetRequest{
			Requests: []*sheets.Request{
				{
					AddSheet: &sheets.AddSheetRequest{
						Properties: &sheets.SheetProperties{
							Title: args.SheetName,
						},
					},
				},
			},
		}

		resp, err := sheetsSrv.Spreadsheets.BatchUpdate(args.SpreadsheetID, reqBody).Do()
		if err != nil {
			return nil, struct{}{}, err
		}

		sheetID := resp.Replies[0].AddSheet.Properties.SheetId
		return NewToolResultText(fmt.Sprintf("Successfully created sheet '%s' (ID: %d) in spreadsheet %s.", args.SheetName, sheetID, args.SpreadsheetID)), struct{}{}, nil
	}
}
