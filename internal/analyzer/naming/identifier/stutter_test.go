package identifier

import "testing"

func stutterHit(line, name, pkg string) string {
	return line + ` type "` + name + `" repeats the package name "` + pkg + `"`
}

func TestCheckStutter(t *testing.T) {
	t.Parallel()

	runRuleCases(t, ID+"/stutter", []ruleCase{
		{
			name: "go type that starts with its package", path: "invoice/a.go",
			source: "package invoice\ntype InvoiceService struct{}\n",
			want:   []string{stutterHit("2", "InvoiceService", "invoice")},
		},
		{
			name: "go silent names", path: "invoice/a.go",
			source: "package invoice\ntype Invoice struct{}\ntype InvoicesService struct{}\n" +
				"type invoiceService struct{}\ntype Service struct{}\ntype LastInvoice struct{}\n" +
				"func InvoiceTotal() {}\nfunc f() {\n\ttype InvoiceRow struct{}\n}\n" +
				"type InvoiceAlias = Service\n",
		},
		{
			name: "go compound package name", path: "httpclient/a.go",
			source: "package httpclient\ntype HTTPClientPool struct{}\ntype HTTPClient struct{}\n",
			want:   []string{stutterHit("2", "HTTPClientPool", "httpclient")},
		},
		{
			name: "go role suffixes are silent", path: "invoice/a.go",
			source: "package invoice\ntype InvoiceRequest struct{}\n" +
				"type InvoiceListResponse struct{}\ntype InvoiceQuery struct{}\n" +
				"type InvoiceEntry struct{}\ntype InvoiceService struct{}\n" +
				"type InvoiceStore struct{}\n",
			want: []string{
				stutterHit("6", "InvoiceService", "invoice"),
				stutterHit("7", "InvoiceStore", "invoice"),
			},
		},
		{
			name: "go main package", path: "cmd/a.go",
			source: "package main\ntype MainLoop struct{}\n",
		},
		{
			name: "go test file is judged like any other", path: "invoice/a_test.go",
			source: "package invoice\ntype InvoiceFixture struct{}\n",
			want:   []string{stutterHit("2", "InvoiceFixture", "invoice")},
		},
		{
			name: "python module", path: "app/invoice.py",
			source: "class InvoiceService:\n    pass\nclass Invoice:\n    pass\n" +
				"class InvoicesService:\n    pass\nclass _InvoiceRow:\n    pass\n" +
				"def f():\n    class InvoiceLine:\n        pass\n",
			want: []string{stutterHit("1", "InvoiceService", "invoice")},
		},
		{
			name: "python module of two words", path: "app/order_item.py",
			source: "class OrderItemRepo:\n    pass\nclass OrderItem:\n    pass\n" +
				"class OrderRepo:\n    pass\n",
			want: []string{stutterHit("1", "OrderItemRepo", "order_item")},
		},
		{
			name: "python module role suffixes are silent", path: "app/chat.py",
			source: "class ChatRequest:\n    pass\nclass ChatResponse:\n    pass\n" +
				"class ChatService:\n    pass\n",
			want: []string{stutterHit("5", "ChatService", "chat")},
		},
		{
			name: "python pytest prefix module is silent", path: "tests/test_invoice.py",
			source: "class TestInvoiceTotal:\n    pass\n",
		},
		{
			name: "python pytest suffix module is silent", path: "app/invoice_test.py",
			source: "class InvoiceTestCase:\n    pass\n",
		},
		{
			name: "python production module still reports", path: "app/invoice.py",
			source: "class InvoiceService:\n    pass\n",
			want:   []string{stutterHit("1", "InvoiceService", "invoice")},
		},
		{
			name: "python package init", path: "app/__init__.py",
			source: "class InitService:\n    pass\n",
		},
		{
			name: "python entry module", path: "app/__main__.py",
			source: "class MainService:\n    pass\n",
		},
		{
			name: "typescript is out of scope", path: "src/invoice.ts",
			source: "export class InvoiceService {}\n",
		},
		{
			name: "dart is out of scope", path: "lib/src/invoice.dart",
			source: "class InvoiceService {}\n",
		},
	})
}
