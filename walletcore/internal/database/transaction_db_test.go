package database

import (
	"database/sql"
	"testing"

	"github.com/danubiobwm/fullcycle3/walletcore/internal/entity"
	_ "github.com/mattn/go-sqlite3"
	"github.com/stretchr/testify/suite"
)

type TransactionDBTestSuite struct {
	suite.Suite
	db            *sql.DB
	client        *entity.Client
	client2       *entity.Client
	accountFrom   *entity.Account
	accountTo     *entity.Account
	transactionDB *TransactionDB
}

func (s *TransactionDBTestSuite) SetupSuite() {
	db, err := sql.Open("sqlite3", ":memory:")
	s.Require().NoError(err)
	s.db = db
	_, err = db.Exec("CREATE TABLE transactions (id TEXT PRIMARY KEY, account_from_id TEXT, account_to_id TEXT, amount REAL, created_at TEXT)")
	s.Require().NoError(err)
	_, err = db.Exec("CREATE TABLE accounts (id TEXT PRIMARY KEY, client_id TEXT, balance REAL, created_at TEXT)")
	s.Require().NoError(err)
	_, err = db.Exec("CREATE TABLE clients (id TEXT PRIMARY KEY, name TEXT, created_at TEXT)")
	s.Require().NoError(err)

	client, err := entity.NewClient("John Doe", "jonh@com.br")
	s.Require().NoError(err)
	s.client = client

	client2, err := entity.NewClient("Jane Doe", "jonh2@com.br")
	s.Require().NoError(err)
	s.client2 = client2

	//create accounts
	accountFrom := entity.NewAccount(s.client)
	accountFrom.Balance = 1000
	s.accountFrom = accountFrom

	accountTo := entity.NewAccount(s.client2)
	accountTo.Balance = 1000
	s.accountTo = accountTo

	s.transactionDB = NewTransactionDB(s.db)
}

func (s *TransactionDBTestSuite) TearDownSuite() {
	s.db.Close()
}

func TestTransactionDBTestSuite(t *testing.T) {
	suite.Run(t, new(TransactionDBTestSuite))
}

func (s *TransactionDBTestSuite) TestCreateTransaction() {
	transaction, err := entity.NewTransaction(s.accountFrom, s.accountTo, 100)
	s.Require().NoError(err)
	s.Require().NotNil(transaction)

	err = s.transactionDB.Create(transaction)
	s.Require().NoError(err)

	var (
		id            string
		accountFromID string
		accountToID   string
		amount        float64
	)
	err = s.db.QueryRow(
		"SELECT id, account_from_id, account_to_id, amount FROM transactions WHERE id = ?",
		transaction.ID,
	).Scan(&id, &accountFromID, &accountToID, &amount)
	s.Require().NoError(err)
	s.Equal(transaction.ID, id)
	s.Equal(s.accountFrom.ID, accountFromID)
	s.Equal(s.accountTo.ID, accountToID)
	s.Equal(transaction.Amount, amount)
}
