package mono

// Connect groups the Mono Connect (account information service) operations.
type Connect struct {
	client *Client

	// Sub-resources.
	Auth         *ConnectAuth
	Accounts     *ConnectAccounts
	Transactions *ConnectTransactions
	Statements   *ConnectStatements
	Enrichment   *ConnectEnrichment
	Investments  *ConnectInvestments
	Partners     *ConnectPartners
}

// ConnectAuth provides the Connect account linking (auth) operations.
type ConnectAuth struct {
	client *Client
}

// ConnectAccounts provides the Connect account operations.
type ConnectAccounts struct {
	client *Client
}

// ConnectTransactions provides the Connect transaction operations.
type ConnectTransactions struct {
	client *Client
}

// ConnectStatements provides the Connect statement operations.
type ConnectStatements struct {
	client *Client
}

// ConnectEnrichment provides the Connect enrichment operations.
type ConnectEnrichment struct {
	client *Client
}

// ConnectInvestments provides the Connect investment operations.
type ConnectInvestments struct {
	client *Client
}

// ConnectPartners provides the Connect partner operations.
type ConnectPartners struct {
	client *Client
}
