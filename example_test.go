package zabbix_test

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/gatework/go-zabbix"
)

func ExampleClient() {
	client, err := zabbix.New("https://zabbix.example.com/api_jsonrpc.php", zabbix.Version74,
		zabbix.WithAPIToken("configured-api-token"))
	if err != nil {
		panic(err)
	}
	defer client.CloseIdleConnections()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	hosts, err := client.Host().Get(ctx, zabbix.HostGetParams{
		Output: zabbix.Fields("hostid", "name"), Limit: 10, SelectInterfaces: zabbix.Count(),
	})
	if err != nil {
		panic(err)
	}
	for _, host := range hosts {
		if host.Interfaces.Count != nil {
			fmt.Println(host.HostID, host.Name, *host.Interfaces.Count)
		}
	}
}

func ExampleClient_Login() {
	client, err := zabbix.New("https://zabbix.example.com/api_jsonrpc.php", zabbix.Version74)
	if err != nil {
		panic(err)
	}
	defer client.CloseIdleConnections()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := client.Login(ctx, "configured-user", "configured-password"); err != nil {
		panic(err)
	}
	defer func() {
		cleanup, stop := context.WithTimeout(context.Background(), 5*time.Second)
		defer stop()
		if err := client.Logout(cleanup); err != nil {
			fmt.Println(err)
		}
	}()
}

func ExampleHostAPI_Update() {
	client, err := zabbix.New("https://zabbix.example.com/api_jsonrpc.php", zabbix.Version74,
		zabbix.WithAPIToken("configured-api-token"))
	if err != nil {
		panic(err)
	}
	defer client.CloseIdleConnections()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	description := ""
	_, err = client.Host().Update(ctx, zabbix.HostUpdateParams{
		HostID: "10084", Description: &description, Tags: []zabbix.TagInput{},
	})
	if apiErr, ok := errors.AsType[*zabbix.APIError](err); ok {
		fmt.Println("Zabbix rejected the update:", apiErr.Code)
	} else if err != nil {
		fmt.Println(err)
	}
}

func ExampleRoleAPI_Update() {
	client, err := zabbix.New("https://zabbix.example.com/api_jsonrpc.php", zabbix.Version74,
		zabbix.WithAPIToken("configured-api-token"))
	if err != nil {
		panic(err)
	}
	defer client.CloseIdleConnections()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	_, err = client.Role().Update(ctx, zabbix.RoleUpdateParams{
		RoleID: "4",
		Rules: &zabbix.RoleRulesInput{
			ServicesReadTag: &zabbix.ServiceAccessTagInput{Tag: ""},
		},
	})
	if err != nil {
		fmt.Println(err)
	}
}

func ExampleItemAPI_Create() {
	client, err := zabbix.New("https://zabbix.example.com/api_jsonrpc.php", zabbix.Version74,
		zabbix.WithAPIToken("configured-api-token"))
	if err != nil {
		panic(err)
	}
	defer client.CloseIdleConnections()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	url, interval, path := "https://example.com/metrics", "1m", "$.value"
	ids, err := client.Item().Create(ctx, zabbix.ItemCreateParams{
		HostID: "10084", Name: "HTTP value", Key: "http.value", Type: 19, ValueType: zabbix.ItemValueTypeFloat,
		URL: &url, Delay: &interval,
		Headers: []zabbix.ItemHTTPFieldInput{{Name: "Accept", Value: "application/json"}},
		Preprocessing: []zabbix.ItemPreprocessingInput{{
			Type: zabbix.PreprocessingTypeJSONPath, Params: &path, OnFailure: zabbix.PreprocessingServerError(),
		}},
	})
	if err != nil {
		fmt.Println(err)
		return
	}
	if id, ok := ids.SingleID(); ok {
		fmt.Println(id)
	}
}

func ExampleAutoregistrationAPI_Update() {
	client, err := zabbix.New("https://zabbix.example.com/api_jsonrpc.php", zabbix.Version74,
		zabbix.WithAPIToken("configured-api-token"))
	if err != nil {
		panic(err)
	}
	defer client.CloseIdleConnections()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	tlsAccept := 1
	if err := client.Autoregistration().Update(ctx, zabbix.AutoregistrationUpdateParams{TLSAccept: &tlsAccept}); err != nil {
		fmt.Println(err)
	}
}

func ExampleHostInterfaceAPI_ReplaceVerified() {
	client, err := zabbix.New("https://monitor.example/api_jsonrpc.php", zabbix.Version74, zabbix.WithAPIToken("configured-api-token"))
	if err != nil {
		panic(err)
	}
	defer client.CloseIdleConnections()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	// The reviewed inventory contains exactly one existing interface.
	receipt, err := client.HostInterface().ReplaceVerified(ctx, zabbix.HostInterfaceReplaceParams{
		HostID: "10084", Interfaces: []zabbix.HostInterfaceUpdateInput{{InterfaceID: new(zabbix.HostInterfaceID("41")), Port: new("10051")}},
	}, []zabbix.HostInterfaceID{"41"})
	if err != nil {
		if failure, ok := errors.AsType[*zabbix.InterfaceReplaceError](err); ok && failure.Stage == zabbix.InterfaceReplaceStageReadback {
			fmt.Println("Reconcile acknowledged IDs", receipt.HostReceipt.IDs(), receipt.InterfaceReceipt.IDs())
		}
		return
	}
	fmt.Println(receipt.ObservedIDs(), receipt.UnverifiedFields())
}
