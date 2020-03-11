package server

import (
	"fmt"
	"io/ioutil"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	ginSwagger "github.com/swaggo/gin-swagger"
	"github.com/swaggo/gin-swagger/swaggerFiles"

	"blockchain.txbooster/blockchain"
	_ "blockchain.txbooster/cmd/docs"
	"blockchain.txbooster/queue"
	"blockchain.txbooster/utils"
)

type RegisterUserForm struct {
	memberId      string `form "memberId"`
	vsCode        string `form "vsCode"`
	countryCode   string `form "countryCode"`
	currencyCode  string `form "currencyCode"`
	memberRole    string `form "memberRole"`
	walletAddress string `form "walletAddress"`
	createdDate   string `form "createdDate"`
}

type TransferCoinForm struct {
	senderWalletAddress   string `json:"senderwalletaddress" 	binding:"required"`
	receiverWalletAddress string `json:"receiverwalletaddress"	binding:"required"`
	amount                string `josn"amount"					binding:"required"`
	fee                   string `josn"fee"						binding:"required"`
	txFlag                string `josn"txflag"					binding:"required"`
}

const (
	REGISTER_USER = "1"
	TRANSFER_COIN = "2"
	GET_BALANCE   = "3"
)

var (
	logger        *utils.Logger
	eventListener *utils.EventListener
	messageQueue  *queue.MessageQueue
	fSetup        *blockchain.FabricSetup
)

type Response struct {
	Status  int    `json:"status" example:"400"`
	Message string `json:"message" example:"ERROR"`
}

// @Summary Issue Coin
// @Description Issue Coin
// @Tags transaction
// @Accept x-www-form-urlencoded
// @Produce  json
// @Param txID body string true "Transaction ID"
// @Param walletAddress body string true "Target Wallet address"
// @Param amount body string true "Amount"
// @Param balance body string true "Balance"
// @Param txTime query string true "transaction time (YYYY-MM-DD HH:MM:SS.SSS)"
// @Success 200 {object} Response "OK"
// @Failure 400 {object} Response "Incorrect arguments. Expecting 2 arguments"
// @Failure 421 {object} Response "Retrieve error"
// @Failure 436 {object} Response "Account not found"
// @Failure 452 {object} Response "Duplicate transaction ID"
// @Failure 462 {object} Response "Incorrect balance"
// @Failure 500 {object} Response "Internal server error"
// @Router /transaction/issuecoin [post]
func issueCoin(c *gin.Context) {

	c.Request.ParseForm()

	tx := c.Request.PostForm["txID"][0] + "," + c.Request.PostForm["walletAddress"][0] +
		"," + c.Request.PostForm["amount"][0] + "," + c.Request.PostForm["balance"][0] +
		"," + c.Request.PostForm["txTime"][0]

	logger.Info("tx : ", tx)

	isSuccess := true

	var args []string

	args = append(args, c.PostForm("txID"))
	args = append(args, c.PostForm("walletAddress"))
	args = append(args, c.PostForm("amount"))
	args = append(args, c.PostForm("balance"))
	args = append(args, c.PostForm("txTime"))

	response, err := fSetup.SingleInvoke("issueCoin", args)
	if err != nil {
		fmt.Printf("Unable to invoke on the chaincode: %v\n", err)
		isSuccess = false
	} else {
		fmt.Printf("Response from the invoke: %s\n", response)
	}

	if response != "200" {
		isSuccess = false
	}

	logger.Info("issueCoin response : ", response)
	if isSuccess {
		c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "message": "OK"})
	} else {
		code, _ := strconv.Atoi(response)
		c.JSON(code, gin.H{"status": response, "message": "ERROR"})
	}
}

func transactionLimit(c *gin.Context) {

	c.Request.ParseForm()

	tx := c.Request.PostForm["txID"][0] + "," + c.Request.PostForm["level"][0] + "," + c.Request.PostForm["oneTimeTransferLimit"][0] + "," +
		c.Request.PostForm["oneTimeWithdrawLimit"][0] + "," +
		c.Request.PostForm["oneDayTransferLimit"][0] + "," + c.Request.PostForm["oneDayWithdrawLimit"][0]

	logger.Info("tx : ", tx)

	isSuccess := true

	var args []string

	args = append(args, c.PostForm("txID"))
	args = append(args, c.PostForm("level"))
	args = append(args, c.PostForm("oneTimeTransferLimit"))
	args = append(args, c.PostForm("oneTimeWithdrawLimit"))
	args = append(args, c.PostForm("oneDayTransferLimit"))
	args = append(args, c.PostForm("oneDayWithdrawLimit"))

	response, err := fSetup.SingleInvoke("setTransactionLimit", args)
	if err != nil {
		fmt.Printf("Unable to invoke on the chaincode: %v\n", err)
		isSuccess = false
	} else {
		fmt.Printf("Response from the invoke: %s\n", response)
	}

	if response != "200" {
		isSuccess = false
	}

	logger.Info("transactionLimit response : ", response)

	if isSuccess {
		c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "message": "OK"})
	} else {
		code, _ := strconv.Atoi(response)
		c.JSON(code, gin.H{"status": response, "message": "ERROR"})
	}
}

// @Summary Register Company
// @Description Registration of Exchange Company member
// @Tags transaction
// @Accept x-www-form-urlencoded
// @Produce json
// @Param txID body string true "Transaction ID"
// @Param memberId body string true "DeX Member ID"
// @Param vsCode body string true "VS Code"
// @Param countryCode body string true "Country Code"
// @Param currencyCode body string true "Currency Code"
// @Param memberRole body string true "Member Role"
// @Param walletAddress body string true "Wallet Address"
// @Param txTime body string true "Transaction time (YYYY-MM-DD HH:MM:SS.SSS)"
// @Param memberLevel body string false "Member Level"
// @Success 200 {object} Response "OK"
// @Failure 400 {object} Response "Incorrect arguments. Expecting 7 arguments"
// @Failure 420 {object} Response "Already registered"
// @Failure 421 {object} Response "Retrieve member error"
// @Failure 422 {object} Response "Invalid argument"
// @Failure 452 {object} Response "Duplicate transaction ID"
// @Failure 500 {object} Response "Internal server error"
// @Router /transaction/registercompany [post]
func registerCompany(c *gin.Context) {

	c.Request.ParseForm()

	tx := c.Request.PostForm["txID"][0] + "," + c.Request.PostForm["memberId"][0] + "," + c.Request.PostForm["vsCode"][0] +
		"," + c.Request.PostForm["countryCode"][0] + "," + c.Request.PostForm["currencyCode"][0] + "," +
		c.Request.PostForm["memberRole"][0] + "," + c.Request.PostForm["walletAddress"][0] + "," + c.Request.PostForm["txTime"][0]

	logger.Info("tx : ", tx)

	isSuccess := true

	var args []string

	args = append(args, c.PostForm("txID"))
	args = append(args, c.PostForm("memberId"))
	args = append(args, c.PostForm("vsCode"))
	args = append(args, c.PostForm("countryCode"))
	args = append(args, c.PostForm("currencyCode"))
	args = append(args, c.PostForm("memberRole"))
	args = append(args, c.PostForm("walletAddress"))
	args = append(args, c.PostForm("txTime"))

	memberLevel := c.PostForm(`memberLevel`)
	if memberLevel == "" {
		args = append(args, `NoLimit`)
	} else {
		args = append(args, memberLevel)
	}

	response, err := fSetup.SingleInvoke("registerMember", args)
	if err != nil {
		fmt.Printf("Unable to invoke on the chaincode: %v\n", err)
		isSuccess = false
	} else {
		fmt.Printf("Response from the invoke: %s\n", response)
	}

	if response != "201" {
		isSuccess = false
	}

	logger.Info("registerCompany response: ", response)

	if isSuccess {
		c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "message": "OK"})
	} else {
		code, _ := strconv.Atoi(response)
		c.JSON(code, gin.H{"status": response, "message": "ERROR"})
	}
}

// @Summary Register User
// @Description Registration of Exchange User member
// @Tags transaction
// @Accept x-www-form-urlencoded
// @Produce json
// @Param txID body string true "Transaction ID"
// @Param memberId body string true "DeX Member ID"
// @Param vsCode body string true "VS Code"
// @Param countryCode body string true "Country Code"
// @Param currencyCode body string true "Currency Code"
// @Param memberRole body string true "Member Role"
// @Param walletAddress body string true "Wallet Address"
// @Param txTime body string true "Transaction time (YYYY-MM-DD HH:MM:SS.SSS)"
// @Param memberLevel body string false "Member Level"
// @Success 200 {object} Response "OK"
// @Failure 400 {object} Response "Incorrect arguments. Expecting 7 arguments"
// @Failure 420 {object} Response "Already registered"
// @Failure 421 {object} Response "Retrieve member error"
// @Failure 422 {object} Response "Invalid argument"
// @Failure 452 {object} Response "Duplicate transaction ID"
// @Failure 500 {object} Response "Internal server error"
// @Router /transaction/registeruser [post]
func registerUser(c *gin.Context) {

	uuid := uuid.Must(uuid.NewUUID())
	uuidStr := uuid.String()

	c.Request.ParseForm()

	tx := uuidStr + "," + REGISTER_USER + "," + c.Request.PostForm["txID"][0] + "," + c.Request.PostForm["memberId"][0] + "," + c.Request.PostForm["vsCode"][0] +
		"," + c.Request.PostForm["countryCode"][0] + "," + c.Request.PostForm["currencyCode"][0] + "," +
		c.Request.PostForm["memberRole"][0] + "," + c.Request.PostForm["walletAddress"][0] + "," + c.Request.PostForm["txTime"][0]

	memberLevel := c.PostForm("memberLevel")
	if memberLevel == "" {
		memberLevel = "NoLimit"
	}
	tx += `,` + memberLevel
	//
	// logger.Info("tx : ", tx)

	isSuccess := true
	msg := "201"

	// if Active == false {
	//	if !MongoDB.Insert(uuidStr, tx) {
	//		msg = "500"
	//	}
	//	c := make([]map[string]string, 1, 1)
	//	c[0] = make(map[string]string)
	//	c[0]["UUID"] = uuidStr
	// } else {

	messageQueue.SendMessage(tx)

	result := make(chan string)

	eventListener.RegisterEvent(uuidStr, result)
	defer eventListener.DeregisterEvent(uuidStr, result)

	msg = <-result
	logger.Info("msg: ", msg)
	if msg != "201" {
		isSuccess = false
	}
	//	}
	// startTime := time.Now()
	// elapsedTime := time.Since(startTime).Nanoseconds() / 1000000

	// logger.Info("goroutine id: ", getGID())

	if isSuccess {
		c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "message": "OK"})
	} else {
		code, _ := strconv.Atoi(msg)
		c.JSON(code, gin.H{"status": code, "message": "ERROR"})
	}
}

// @Summary Transfer Coin
// @Description Transfer coin from sender account to receiver account
// @Tags transaction
// @Accept x-www-form-urlencoded
// @Produce json
// @Param txID body string true "Transaction ID"
// @Param senderWalletAddress body string true "Sender Wallet Address"
// @Param senderBalance body string true "Sender Wallet Current Balance"
// @Param receiverWalletAddress body string true "Receiver Wallet Address"
// @Param receiverBalance body string true "Receiver Wallet Current Balance"
// @Param amount body string true "Amount"
// @Param fee body string true "Fee"
// @Param txFlag body integer true "1 : C2C, 2: B2C, 3: B2B, 4: E-Charge"
// @Param txTime body string true "Transaction time (YYYY-MM-DD HH:MM:SS.SSS)"
// @Success 200 {object} Response "OK"
// @Failure 400 {object} Response "Incorrect arguments. Expecting 4 arguments"
// @Failure 421 {object} Response "Retrieve member error"
// @Failure 422 {object} Response "Invalid argument"
// @Failure 430 {object} Response "Sender account not found"
// @Failure 431 {object} Response "Sender account frozen"
// @Failure 432 {object} Response "Sender account insufficient balance"
// @Failure 433 {object} Response "Receiver account not found"
// @Failure 434 {object} Response "Receiver account frozen"
// @Failure 440 {object} Response "One time transfer limit error"
// @Failure 441 {object} Response "One day transfer limit error"
// @Failure 442 {object} Response "Custom one time transfer limit error"
// @Failure 443 {object} Response "Custom one day transfer limit error"
// @Failure 444 {object} Response "Receiver wallet limit error"
// @Failure 452 {object} Response "Duplicate transaction ID"
// @Failure 460 {object} Response "Incorrect sender balance"
// @Failure 461 {object} Response "Incorrect receiver balance"
// @Failure 500 {object} Response "Internal server error"
// @Router /transaction/transfercoin [post]
func transferCoin(c *gin.Context) {

	uuid := uuid.Must(uuid.NewUUID())
	uuidStr := uuid.String()

	c.Request.ParseForm()
	tx := uuidStr + "," + TRANSFER_COIN + "," + c.Request.PostForm["txID"][0] + "," +
		c.Request.PostForm["senderWalletAddress"][0] + "," + c.Request.PostForm["senderBalance"][0] + "," +
		c.Request.PostForm["receiverWalletAddress"][0] + "," + c.Request.PostForm["receiverBalance"][0] + "," +
		c.Request.PostForm["amount"][0] + "," +
		c.Request.PostForm["fee"][0] + "," + c.Request.PostForm["txFlag"][0] + "," + c.Request.PostForm["txTime"][0]

	logger.Info("tx : ", tx)

	isSuccess := true
	msg := "200"

	// if Active == false {
	//	if !MongoDB.Insert(uuidStr, tx) {
	//		msg = "500"
	//	}
	//	c := make([]map[string]string, 1, 1)
	//	c[0] = make(map[string]string)
	//	c[0]["UUID"] = uuidStr
	// } else {
	messageQueue.SendMessage(tx)

	result := make(chan string)

	eventListener.RegisterEvent(uuidStr, result)
	defer eventListener.DeregisterEvent(uuidStr, result)

	msg = <-result
	logger.Info("msg: ", msg)
	if msg != "200" {
		isSuccess = false
	}
	//	}

	if isSuccess {
		c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "message": "OK"})
	} else {
		code, _ := strconv.Atoi(msg)
		c.JSON(code, gin.H{"status": code, "message": "ERROR"})
	}

}

// @Summary Rollback
// @Description Rollback
// @Tags transaction
// @Accept x-www-form-urlencoded
// @Produce json
// @Param txID body string true "Transaction ID"
// @Param senderWalletAddress body string true "Sender Wallet Address"
// @Param senderBalance body string true "Sender Wallet Current Balance"
// @Param receiverWalletAddress body string true "Receiver Wallet Address"
// @Param receiverBalance body string true "Receiver Wallet Current Balance"
// @Param amount body string true "Amount"
// @Param fee body string true "Fee"
// @Param feeToGo body string true "Fee To Go(Admin Account/Wallet Address)"
// @Param txFlag body integer true "1 : C2C, 2: B2C, 3: B2B, 4: E-Charge, 5: RollBack"
// @Param txTime body string true "Transaction time (YYYY-MM-DD HH:MM:SS.SSS)"
// @Success 200 {object} Response "OK"
// @Failure 400 {object} Response "Incorrect arguments. Expecting 10 arguments"
// @Failure 500 {object} Response "Internal server error"
// @Router /transaction/registercompany [post]
func rollback(c *gin.Context) {

	// c.Request.ParseForm()
	//
	// tx := c.Request.PostForm["txID"][0] + "," + c.Request.PostForm["memberId"][0] + "," + c.Request.PostForm["vsCode"][0] +
	// 	"," + c.Request.PostForm["countryCode"][0] + "," + c.Request.PostForm["currencyCode"][0] + "," +
	// 	c.Request.PostForm["memberRole"][0] + "," + c.Request.PostForm["walletAddress"][0] + "," + c.Request.PostForm["txTime"][0]
	//
	// logger.Info("tx : ", tx)

	var args []string

	args = append(args, c.PostForm("txID"))
	args = append(args, c.PostForm("senderWalletAddress"))
	args = append(args, c.PostForm("senderBalance"))
	args = append(args, c.PostForm("receiverWalletAddress"))
	args = append(args, c.PostForm("receiverBalance"))
	args = append(args, c.PostForm("amount"))
	args = append(args, c.PostForm("fee"))
	args = append(args, c.PostForm("txFlag"))
	args = append(args, c.PostForm("txTime"))
	args = append(args, c.DefaultPostForm(`feeToGo`, "elmo"))

	argsString := strings.Join(args, ",")

	logger.Info("rollback tx: ", argsString)

	if len(args) == 10 {
		_, err := fSetup.SingleInvoke("rollback", args)
		if err != nil {
			logger.Error(err.Error())
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		} else {
			logger.Info("rollback :" + argsString + " 200 OK")
			c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "message": "OK"})
		}
	} else {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Incorrect arguments. Expecting 10 arguments"})
	}

}

// @Summary Get Balance
// @Description Get E-token balance which is stored in blockchain
// @Tags transaction
// @Produce  json
// @Param walletAddress query string true "target wallet address"
// @Param balance query string true "target wallet balance"
// @Param txTime query string true "transaction time (YYYY-MM-DD HH:MM:SS.SSS)"
// @Success 200 {object} Response "OK"
// @Failure 400 {object} Response "Incorrect arguments. Expecting 2 arguments"
// @Failure 421 {object} Response "Retrieve error"
// @Failure 422 {object} Response "Invalid argument"
// @Failure 436 {object} Response "Account not found"
// @Failure 452 {object} Response "Duplicate transaction ID"
// @Failure 462 {object} Response "Incorrect balance"
// @Failure 500 {object} Response "Internal server error"
// @Router /transaction/getbalance [get]
func getBalance(c *gin.Context) {

	uuid := uuid.Must(uuid.NewUUID())
	uuidStr := uuid.String()

	q := c.Request.URL.Query()

	logger.Info(q["walletAddress"][0], q["balance"][0])

	tx := uuidStr + "," + GET_BALANCE + "," + q["walletAddress"][0] + "," + q["balance"][0]

	logger.Info("tx : ", tx)

	messageQueue.SendMessage(tx)

	result := make(chan string)

	eventListener.RegisterEvent(uuidStr, result)
	defer eventListener.DeregisterEvent(uuidStr, result)

	msg := <-result
	logger.Info("msg: ", msg)

	if msg == q["balance"][0] {
		c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "message": msg})
	} else {
		code, _ := strconv.Atoi(msg)
		c.JSON(code, gin.H{"status": code, "message": "ERROR"})
	}

}

func test(c *gin.Context) {

	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "message": "test"})
}

// @Summary Freeze Member Account
// @Description Freeze Member Account
// @Tags transaction
// @Accept x-www-form-urlencoded
// @Produce  json
// @Param txID body string true "Transaction ID"
// @Param walletAddress body string true "Target Wallet address"
// @Param balance body string true "Target Wallet balance"
// @Param txTime query string true "transaction time (YYYY-MM-DD HH:MM:SS.SSS)"
// @Success 200 {object} Response "OK"
// @Failure 400 {object} Response "Incorrect arguments. Expecting 1 arguments"
// @Failure 421 {object} Response "Retrieve member error"
// @Failure 436 {object} Response "Account not found"
// @Failure 451 {object} Response "Already frozen member"
// @Failure 452 {object} Response "Duplicate transaction ID"
// @Failure 462 {object} Response "Incorrect balance"
// @Failure 500 {object} Response "Internal server error"
// @Router /transaction/freezeaccount [post]
func freezeMemberAccount(c *gin.Context) {

	c.Request.ParseForm()

	tx := c.Request.PostForm["txID"][0] + "," + c.Request.PostForm["walletAddress"][0] + "," +
		c.Request.PostForm["balance"][0] + "," + c.Request.PostForm["txTime"][0]

	logger.Info("tx : ", tx)

	isSuccess := true

	var args []string

	args = append(args, c.PostForm("txID"))
	args = append(args, c.PostForm("walletAddress"))
	args = append(args, c.PostForm("balance"))
	args = append(args, c.PostForm("txTime"))

	response, err := fSetup.SingleInvoke("freezeMemberAccount", args)
	if err != nil {
		fmt.Printf("Unable to invoke on the chaincode: %v\n", err)
		isSuccess = false
	} else {
		fmt.Printf("Response from the invoke: %s\n", response)
	}

	if response != "200" {
		isSuccess = false
	}

	logger.Info("freezeMemberAccount response: ", response)

	if isSuccess {
		c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "message": "OK"})
	} else {
		code, _ := strconv.Atoi(response)
		c.JSON(code, gin.H{"status": response, "message": "ERROR"})
	}
}

// @Summary Recover Frozen Member
// @Description Recover Frozen Member
// @Tags transaction
// @Accept x-www-form-urlencoded
// @Produce  json
// @Param txID body string true "Transaction ID"
// @Param walletAddress body string true "Target Wallet address"
// @Param balance body string true "Target Wallet balance"
// @Param txTime query string true "transaction time (YYYY-MM-DD HH:MM:SS.SSS)"
// @Success 200 {object} Response "OK"
// @Failure 400 {object} Response "Incorrect arguments. Expecting 1 arguments"
// @Failure 421 {object} Response "Retrieve member error"
// @Failure 436 {object} Response "Account not found"
// @Failure 451 {object} Response "Already frozen member"
// @Failure 452 {object} Response "Duplicate transaction ID"
// @Failure 462 {object} Response "Incorrect balance"
// @Failure 500 {object} Response "Internal server error"
// @Router /transaction/recoverfrozenaccount [post]
func recoverFrozenMemberAccount(c *gin.Context) {

	c.Request.ParseForm()

	tx := c.Request.PostForm["txID"][0] + "," + c.Request.PostForm["walletAddress"][0] + "," +
		c.Request.PostForm["balance"][0] + "," + c.Request.PostForm["txTime"][0]

	logger.Info("tx : ", tx)

	isSuccess := true

	var args []string

	args = append(args, c.PostForm("txID"))
	args = append(args, c.PostForm("walletAddress"))
	args = append(args, c.PostForm("balance"))
	args = append(args, c.PostForm("txTime"))

	response, err := fSetup.SingleInvoke("recoverFrozenMemberAccount", args)
	if err != nil {
		fmt.Printf("Unable to invoke on the chaincode: %v\n", err)
		isSuccess = false
	} else {
		fmt.Printf("Response from the invoke: %s\n", response)
	}

	if response != "200" {
		isSuccess = false
	}

	logger.Info("recoverFrozenMemberAccount response: ", response)

	if isSuccess {
		c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "message": "OK"})
	} else {
		code, _ := strconv.Atoi(response)
		c.JSON(code, gin.H{"status": response, "message": "ERROR"})
	}
}

func SetupRouter(f *blockchain.FabricSetup) *gin.Engine {

	logger = utils.NewLogger()

	gin.SetMode(gin.ReleaseMode)
	gin.DefaultWriter = ioutil.Discard

	eventListener = utils.NewEventListener("result")
	messageQueue = queue.NewMessageQueue()

	fSetup = f

	r := gin.Default()

	api := r.Group(`/api`)
	{
		v1 := api.Group(`/v1`)
		{
			tx := v1.Group(`/transaction`)
			{
				tx.GET("/getbalance", getBalance)
				tx.POST("/registercompany", registerCompany)
				tx.POST("/registeruser", registerUser)
				tx.POST("/transfercoin", transferCoin)
				tx.POST("/rollback", rollback)
				tx.POST("/issuecoin", issueCoin)
				tx.POST("/transactionlimit", transactionLimit)
				tx.POST("/freezeaccount", freezeMemberAccount)
				tx.POST("/recoverfrozenaccount", recoverFrozenMemberAccount)
			}
			v1.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
		}
	}

	r.HEAD("/", test)

	return r
}
