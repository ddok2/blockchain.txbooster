package server

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"blockchain.txbooster/blockchain"
	"blockchain.txbooster/cmd/common"
	_ "blockchain.txbooster/cmd/docs"
	"blockchain.txbooster/queue"
	"blockchain.txbooster/utils"
	"github.com/gin-contrib/gzip"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	ginSwagger "github.com/swaggo/gin-swagger"
	"github.com/swaggo/gin-swagger/swaggerFiles"
)

const (
	RegisterUser = "1"
	TransferCoin = "2"
	GetBalance   = "3"
	Payment      = "4"
)

var (
	logger        *utils.Logger
	eventListener *utils.EventListener
	queueList     *queue.QueueList
	fSetup        *blockchain.FabricSetup
)

func SetupRouter(f *blockchain.FabricSetup, q *queue.QueueList) *gin.Engine {
	logger = utils.NewLogger()

	eventListener = utils.NewEventListener("result")
	queueList = q

	fSetup = f

	gin.SetMode(gin.ReleaseMode)

	logFileName := "./log/access-" + time.Now().Format("2006-01-02-150405") + ".log"
	pip, _ := os.Create(logFileName)
	gin.DefaultWriter = io.MultiWriter(pip) // gin.DefaultWriter = ioutil.Discard

	r := gin.New()
	r.Use(gin.LoggerWithFormatter(func(param gin.LogFormatterParams) string {
		return fmt.Sprintf("%s - [%s] \"%s %s %s %d %s \"%s\" %s\"\n",
			param.ClientIP,
			param.TimeStamp.Format(time.RFC822Z),
			param.Method,
			param.Path,
			param.Request.Proto,
			param.StatusCode,
			param.Latency,
			param.Request.UserAgent(),
			param.ErrorMessage,
		)
	}))
	r.Use(gzip.Gzip(gzip.BestSpeed))
	r.Use(gin.Recovery())

	api := r.Group(`/api`)
	{
		v1 := api.Group(`/v1`)
		{
			v1.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
			v1.GET("/queue/count", getQueueSize)

			tx := v1.Group("/transaction")
			{
				tx.GET("/getbalance", getBalance)
				tx.POST("/registercompany", registerCompany)
				tx.POST("/registeruser", registerUser)
				tx.POST("/transfercoin", transferCoin)
				tx.POST("/rollback", rollback)
				tx.POST("/issuecoin", issueCoin)
				tx.POST("/issuediscounttoken", issueDiscountToken)
				tx.POST("/orderdiscounttoken", orderDiscountToken)
				tx.POST("/transactionlimit", transactionLimit)
				tx.POST("/freezeaccount", freezeMemberAccount)
				tx.POST("/recoverfrozenaccount", recoverFrozenMemberAccount)
				tx.POST("/payment", payment)
			}
		}
	}
	r.HEAD("/", test)

	return r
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
// @Success 200 {object} common.Response "OK"
// @Failure 400 {object} common.Response "Incorrect arguments. Expecting 4 arguments"
// @Failure 421 {object} common.Response "Retrieve error"
// @Failure 436 {object} common.Response "Account not found"
// @Failure 452 {object} common.Response "Duplicate transaction ID"
// @Failure 462 {object} common.Response "Incorrect balance"
// @Failure 500 {object} common.Response "Internal server error"
// @Router /transaction/issuecoin [post]
func issueCoin(c *gin.Context) {
	args := []string{
		c.PostForm("txID"),
		c.PostForm("walletAddress"),
		c.PostForm("amount"),
		c.PostForm("balance"),
		c.PostForm("txTime"),
	}
	res := common.Response{}
	for _, arg := range args { // check undefined argument
		if arg == "" {
			res.Status = http.StatusBadRequest
			res.Message = "Incorrect arguments. Expecting 4 arguments"
			c.JSON(res.Status, res)
			return
		}
	}

	tx := strings.Join(args, ",")

	response, err := fSetup.SingleInvoke("issueCoin", args)
	if err != nil {
		logger.Error(err.Error())
		res.Status = http.StatusInternalServerError
		res.Message = err.Error()
		c.JSON(res.Status, res)
		return
	}

	logger.Info("tx : ", tx, "resp : ", response)

	if response == "200" {
		logger.Info("issueCoin response : ", response)
		res.Status = http.StatusOK
		res.Message = "OK"
		c.JSON(res.Status, res)
		return
	}
	code, _ := strconv.Atoi(response)
	c.JSON(code, gin.H{"status": response, "message": "error"})
}

func issueDiscountToken(c *gin.Context) {
	args := []string{
		c.PostForm("txID"),
		c.PostForm("tokenID"),
		c.PostForm("issuerID"),
		c.PostForm("amount"),
		c.PostForm("maturityDate"),
		c.PostForm("discountRate"),
		c.PostForm("dtWalletID"),
		c.PostForm("txTime"),
	}

	for _, arg := range args { // check undefined argument
		if arg == "" {
			c.Status(http.StatusBadRequest)
			return
		}
	}

	tx := strings.Join(args, ",")

	response, err := fSetup.SingleInvoke("issueDiscountToken", args)
	if err != nil {
		logger.Error(err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{"status": response, "message": err.Error()})
		return
	}

	logger.Info("tx : ", tx, "resp : ", response)

	if response == "200" {
		logger.Info("issueDiscountToken response : ", response)
		c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "message": "OK"})
		return
	}
	code, _ := strconv.Atoi(response)
	c.JSON(code, gin.H{"status": response, "message": "error"})
}

func orderDiscountToken(c *gin.Context) {
	args := []string{
		c.PostForm("txID"),
		c.PostForm("buyerWalletAddress"),
		c.PostForm("buyerBalance"),
		c.PostForm("buyerDTWalletID"),
		c.PostForm("buyerDTWalletBalance"),
		c.PostForm("sellerWalletAddress"),
		c.PostForm("sellerBalance"),
		c.PostForm("sellerDTWalletID"),
		c.PostForm("sellerDTWalletBalance"),
		c.PostForm("tokenID"),
		c.PostForm("amount"),
		c.PostForm("discountRate"),
		c.PostForm("fee"),
		c.PostForm("paymentMethod"),
		c.PostForm("price"),
		c.PostForm("txTime"),
	}

	for _, arg := range args { // check undefined argument
		if arg == "" {
			c.Status(http.StatusBadRequest)
			return
		}
	}

	tx := strings.Join(args, ",")

	response, err := fSetup.SingleInvoke("orderDiscountToken", args)
	if err != nil {
		logger.Error(err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{"status": response, "message": err.Error()})
		return
	}

	logger.Info("tx : ", tx, "resp : ", response)

	if response == "200" {
		logger.Info("orderDiscountToken response : ", response)
		c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "message": "OK"})
		return
	}
	code, _ := strconv.Atoi(response)
	c.JSON(code, gin.H{"status": response, "message": "error"})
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
// @Success 200 {object} common.Response "OK"
// @Failure 400 {object} common.Response "Incorrect arguments. Expecting 7 arguments"
// @Failure 420 {object} common.Response "Already registered"
// @Failure 421 {object} common.Response "Retrieve member error"
// @Failure 422 {object} common.Response "Invalid argument"
// @Failure 452 {object} common.Response "Duplicate transaction ID"
// @Failure 500 {object} common.Response "Internal server error"
// @Router /transaction/registercompany [post]
func registerCompany(c *gin.Context) {
	args := []string{
		c.PostForm("txID"),
		c.PostForm("memberId"),
		c.PostForm("vsCode"),
		c.PostForm("countryCode"),
		c.PostForm("currencyCode"),
		c.PostForm("memberRole"),
		c.PostForm("walletAddress"),
		c.PostForm("txTime"),
		c.DefaultPostForm("memberLevel", "NoLimit"),
	}
	for _, arg := range args {
		if arg == "" {
			c.Status(http.StatusBadRequest)
			return
		}
	}

	tx := strings.Join(args, ",")

	response, err := fSetup.SingleInvoke("registerMember", args)
	if err != nil {
		logger.Error("[registerCompany] - " + err.Error())
		c.JSON(http.StatusInternalServerError,
			gin.H{"status": http.StatusInternalServerError, "message": err.Error()})
		return
	}

	logger.Info("[registerCompany] - tx : ", tx, ", resp : ", response)

	if response == "201" {
		c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "message": "OK"})
		return
	}

	code, _ := strconv.Atoi(response)
	c.JSON(code, gin.H{"status": response, "message": "ERROR"})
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
// @Success 200 {object} common.Response "OK"
// @Failure 400 {object} common.Response "Incorrect arguments. Expecting 7 arguments"
// @Failure 420 {object} common.Response "Already registered"
// @Failure 421 {object} common.Response "Retrieve member error"
// @Failure 422 {object} common.Response "Invalid argument"
// @Failure 452 {object} common.Response "Duplicate transaction ID"
// @Failure 500 {object} common.Response "Internal server error"
// @Router /transaction/registeruser [post]
func registerUser(c *gin.Context) {
	uuidStr := uuid.Must(uuid.NewUUID()).String()
	args := []string{
		uuidStr,
		RegisterUser,
		c.PostForm("txID"),
		c.PostForm("memberId"),
		c.PostForm("vsCode"),
		c.PostForm("countryCode"),
		c.PostForm("currencyCode"),
		c.PostForm("memberRole"),
		c.PostForm("walletAddress"),
		c.PostForm("txTime"),
		c.DefaultPostForm("memberLevel", "NoLimit"),
	}
	res := common.Response{
		Status:  http.StatusOK,
		Message: "OK",
	}

	for _, arg := range args {
		if arg == "" {
			res.Status = http.StatusBadRequest
			res.Message = "Incorrect arguments. Expecting 7 arguments"
			c.JSON(res.Status, res)
			return
		}
	}

	tx := strings.Join(args, ",")

	// queueList[len(queueList)-1].SendMessage(tx)
	queueList.SelectMessageQueue(args).SendMessage(tx)
	result := make(chan string)

	eventListener.RegisterEvent(uuidStr, result)
	defer eventListener.DeregisterEvent(uuidStr, result)

	msg := <-result

	logger.Info("[registerUser] - tx : ", tx, ", resp : ", msg)

	if msg != "201" {
		res.Status = http.StatusInternalServerError
		res.Message = msg
		c.JSON(res.Status, res)
		return
	}
	c.JSON(res.Status, res)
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
// @Param txFlag body integer true "1 : P2P, 2: E2A, 3: E2E, 4: E-Charge, 5: RollBack, 6: A2C, 7: C2A, 8: C2C, 9:CashOut"
// @Param txTime body string true "Transaction time (YYYY-MM-DD HH:MM:SS.SSS)"
// @Success 200 {object} common.Response "OK"
// @Failure 400 {object} common.Response "Incorrect arguments. Expecting 10 arguments"
// @Failure 421 {object} common.Response "Retrieve member error"
// @Failure 422 {object} common.Response "Invalid argument"
// @Failure 430 {object} common.Response "Sender account not found"
// @Failure 431 {object} common.Response "Sender account frozen"
// @Failure 432 {object} common.Response "Sender account insufficient balance"
// @Failure 433 {object} common.Response "Receiver account not found"
// @Failure 434 {object} common.Response "Receiver account frozen"
// @Failure 440 {object} common.Response "One time transfer limit error"
// @Failure 441 {object} common.Response "One day transfer limit error"
// @Failure 442 {object} common.Response "Custom one time transfer limit error"
// @Failure 443 {object} common.Response "Custom one day transfer limit error"
// @Failure 444 {object} common.Response "Receiver wallet limit error"
// @Failure 452 {object} common.Response "Duplicate transaction ID"
// @Failure 460 {object} common.Response "Incorrect sender balance"
// @Failure 461 {object} common.Response "Incorrect receiver balance"
// @Failure 500 {object} common.Response "Internal server error"
// @Router /transaction/transfercoin [post]
func transferCoin(c *gin.Context) {
	uuidStr := uuid.Must(uuid.NewUUID()).String()
	args := []string{
		uuidStr,
		TransferCoin,
		c.PostForm("txID"),
		c.PostForm("senderWalletAddress"),
		c.PostForm("senderBalance"),
		c.PostForm("receiverWalletAddress"),
		c.PostForm("receiverBalance"),
		c.PostForm("amount"),
		c.PostForm("fee"),
		c.PostForm("txFlag"),
		c.PostForm("txTime"),
		c.DefaultPostForm("feeToGo", "elmo"),
	}
	res := common.Response{
		Status:  http.StatusOK,
		Message: "OK",
	}
	for _, arg := range args {
		if arg == "" {
			res.Status = http.StatusBadRequest
			res.Message = "Incorrect arguments. Expecting 10 arguments"
			c.JSON(res.Status, res)
			return
		}
	}

	tx := strings.Join(args, ",")

	// queueList[len(queueList)-1].SendMessage(tx)
	queueList.SelectMessageQueue(args).SendMessage(tx)
	result := make(chan string)

	eventListener.RegisterEvent(uuidStr, result)
	defer eventListener.DeregisterEvent(uuidStr, result)

	msg := <-result
	logger.Info("[transferCoin] - tx : ", tx, ", resp : ", msg)
	if msg != "200" {
		res.Status = http.StatusInternalServerError
		res.Message = msg
		c.JSON(res.Status, res)
		return
	}

	c.JSON(res.Status, res)
}

// @Summary Payment
// @Description payment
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
// @Param txFlag body integer true "1 : P2P, 2: E2A, 3: E2E, 4: E-Charge, 5: RollBack, 6: A2C, 7: C2A, 8: C2C, 9:CashOut"
// @Param txTime body string true "Transaction time (YYYY-MM-DD HH:MM:SS.SSS)"
// @Success 200 {object} common.Response "OK"
// @Failure 400 {object} common.Response "Incorrect arguments. Expecting 10 arguments"
// @Failure 421 {object} common.Response "Retrieve member error"
// @Failure 422 {object} common.Response "Invalid argument"
// @Failure 430 {object} common.Response "Sender account not found"
// @Failure 431 {object} common.Response "Sender account frozen"
// @Failure 432 {object} common.Response "Sender account insufficient balance"
// @Failure 433 {object} common.Response "Receiver account not found"
// @Failure 434 {object} common.Response "Receiver account frozen"
// @Failure 440 {object} common.Response "One time transfer limit error"
// @Failure 441 {object} common.Response "One day transfer limit error"
// @Failure 442 {object} common.Response "Custom one time transfer limit error"
// @Failure 443 {object} common.Response "Custom one day transfer limit error"
// @Failure 444 {object} common.Response "Receiver wallet limit error"
// @Failure 452 {object} common.Response "Duplicate transaction ID"
// @Failure 460 {object} common.Response "Incorrect sender balance"
// @Failure 461 {object} common.Response "Incorrect receiver balance"
// @Failure 500 {object} common.Response "Internal server error"
// @Router /transaction/payment [post]
func payment(c *gin.Context) {
	uuidStr := uuid.Must(uuid.NewUUID()).String()
	args := []string{
		uuidStr,
		Payment,
		c.PostForm("txID"),
		c.PostForm("senderWalletAddress"),
		c.PostForm("senderBalance"),
		c.PostForm("receiverWalletAddress"),
		c.PostForm("receiverBalance"),
		c.PostForm("amount"),
		c.PostForm("fee"),
		c.PostForm("txFlag"),
		c.PostForm("txTime"),
		c.DefaultPostForm("feeToGo", "elmo"),
	}
	res := common.Response{
		Status:  http.StatusOK,
		Message: "OK",
	}
	for _, arg := range args {
		if arg == "" {
			res.Status = http.StatusBadRequest
			res.Message = "Incorrect arguments. Expecting 10 arguments"
			c.JSON(res.Status, res)
			return
		}
	}

	tx := strings.Join(args, ",")

	// queueIndex := utils.SelectQueueIndex(args[5], len(queueList))
	// queueList[queueIndex].SendMessage(tx)
	queueList.SelectMessageQueue(args).SendMessage(tx)
	result := make(chan string)

	eventListener.RegisterEvent(uuidStr, result)
	defer eventListener.DeregisterEvent(uuidStr, result)

	msg := <-result
	logger.Info("[payment] - tx : ", tx, ", resp : ", msg)
	if msg != "200" {
		res.Status = http.StatusInternalServerError
		res.Message = msg
		c.JSON(res.Status, res)
		return
	}
	c.JSON(res.Status, res)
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
// @Param txFlag body integer true "1 : P2P, 2: E2A, 3: E2E, 4: E-Charge, 5: RollBack, 6: A2C, 7: C2A, 8: C2C, 9:CashOut"
// @Param txTime body string true "Transaction time (YYYY-MM-DD HH:MM:SS.SSS)"
// @Success 200 {object} common.Response "OK"
// @Failure 400 {object} common.Response "Incorrect arguments. Expecting 10 arguments"
// @Failure 500 {object} common.Response "Internal server error"
// @Router /transaction/registercompany [post]
func rollback(c *gin.Context) {
	res := common.Response{
		Status:  http.StatusOK,
		Message: "OK",
	}
	args := []string{
		c.PostForm("txID"),
		c.PostForm("senderWalletAddress"),
		c.PostForm("senderBalance"),
		c.PostForm("receiverWalletAddress"),
		c.PostForm("receiverBalance"),
		c.PostForm("amount"),
		c.PostForm("fee"),
		c.PostForm("txFlag"),
		c.PostForm("txTime"),
		c.DefaultPostForm("feeToGo", "elmo"),
	}
	for _, arg := range args {
		if arg == "" {
			res.Status = http.StatusBadRequest
			res.Message = "Incorrect arguments. Expecting " +
				strconv.Itoa(len(args)) + " arguments"
			c.JSON(res.Status, res.Message)
			return
		}
	}
	tx := strings.Join(args, ",")

	senderBalance, err := decimal.NewFromString(args[2])
	if err != nil {
		handleRollbackError(c, tx, err, res)
		return
	}
	receiverBalance, err := decimal.NewFromString(args[4])
	if err != nil {
		handleRollbackError(c, tx, err, res)
		return
	}
	amount, err := decimal.NewFromString(args[5])
	if err != nil {
		handleRollbackError(c, tx, err, res)
		return
	}
	fee, err := decimal.NewFromString(args[6])
	if err != nil {
		handleRollbackError(c, tx, err, res)
		return
	}

	senderBalance = senderBalance.Sub(amount.Add(fee))
	receiverBalance = receiverBalance.Add(amount)

	args[2] = senderBalance.String()
	args[4] = receiverBalance.String()

	_, err = fSetup.SingleInvoke("rollback", args)
	if err != nil {
		handleRollbackError(c, tx, err, res)
		return
	}
	logger.Info("[rollback] - tx :" + tx + ", resp : 200 OK")
	c.JSON(res.Status, res)
}

func handleRollbackError(c *gin.Context, tx string, err error, res common.Response) {
	logger.Error("[rollback] - tx :" + tx + ", resp : " + err.Error())
	res.Status = http.StatusInternalServerError
	res.Message = err.Error()
	c.JSON(res.Status, res)
}

// @Summary Get Balance
// @Description Get E-token balance which is stored in blockchain
// @Tags transaction
// @Produce  json
// @Param txID body string true "Transaction ID"
// @Param walletAddress query string true "target wallet address"
// @Param balance query string true "target wallet balance"
// @Param txTime query string true "transaction time (YYYY-MM-DD HH:MM:SS.SSS)"
// @Success 200 {object} common.Response "OK"
// @Failure 400 {object} common.Response "Incorrect arguments. Expecting 2 arguments"
// @Failure 421 {object} common.Response "Retrieve error"
// @Failure 422 {object} common.Response "Invalid argument"
// @Failure 436 {object} common.Response "Account not found"
// @Failure 452 {object} common.Response "Duplicate transaction ID"
// @Failure 462 {object} common.Response "Incorrect balance"
// @Failure 500 {object} common.Response "Internal server error"
// @Router /transaction/getbalance [get]
func getBalance(c *gin.Context) {
	uuidStr := uuid.Must(uuid.NewUUID()).String()
	args := []string{
		uuidStr,
		GetBalance,
		c.Query("walletAddress"),
		c.Query("balance"),
	}
	res := common.Response{
		Status: http.StatusOK,
	}
	for _, arg := range args {
		if arg == "" {
			res.Status = http.StatusBadRequest
			res.Message = "Incorrect arguments. Expecting 2 arguments"
			c.JSON(res.Status, res)
			return
		}
	}

	tx := strings.Join(args, ",")

	// queueList[len(queueList)-1].SendMessage(tx)
	queueList.SelectMessageQueue(args).SendMessage(tx)

	result := make(chan string)

	eventListener.RegisterEvent(uuidStr, result)
	defer eventListener.DeregisterEvent(uuidStr, result)

	msg := <-result
	logger.Info("[getBalance] - tx : ", tx, ", resp : ", msg)

	if msg == args[3] {
		res.Message = args[3]
		c.JSON(res.Status, res)
		return
	}
	c.JSON(http.StatusInternalServerError,
		gin.H{"status": msg, "message": http.StatusInternalServerError},
	)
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
// @Success 200 {object} common.Response "OK"
// @Failure 400 {object} common.Response "Incorrect arguments. Expecting 4 arguments"
// @Failure 421 {object} common.Response "Retrieve member error"
// @Failure 436 {object} common.Response "Account not found"
// @Failure 451 {object} common.Response "Already frozen member"
// @Failure 452 {object} common.Response "Duplicate transaction ID"
// @Failure 462 {object} common.Response "Incorrect balance"
// @Failure 500 {object} common.Response "Internal server error"
// @Router /transaction/freezeaccount [post]
func freezeMemberAccount(c *gin.Context) {
	res := common.Response{
		Status:  http.StatusOK,
		Message: "OK",
	}
	args := []string{
		c.PostForm("txID"),
		c.PostForm("walletAddress"),
		c.PostForm("balance"),
		c.PostForm("txTime"),
	}
	for _, arg := range args {
		if arg == "" {
			c.Status(http.StatusBadRequest)
			return
		}
	}

	response, err := fSetup.SingleInvoke("freezeMemberAccount", args)
	if err != nil {
		res.Status = http.StatusInternalServerError
		res.Message = err.Error()
	}

	if response != "200" {
		res.Status = http.StatusInternalServerError
		res.Message = response
	}

	c.JSON(res.Status, res)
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
// @Success 200 {object} common.Response "OK"
// @Failure 400 {object} common.Response "Incorrect arguments. Expecting 4 arguments"
// @Failure 421 {object} common.Response "Retrieve member error"
// @Failure 436 {object} common.Response "Account not found"
// @Failure 451 {object} common.Response "Already frozen member"
// @Failure 452 {object} common.Response "Duplicate transaction ID"
// @Failure 462 {object} common.Response "Incorrect balance"
// @Failure 500 {object} common.Response "Internal server error"
// @Router /transaction/recoverfrozenaccount [post]
func recoverFrozenMemberAccount(c *gin.Context) {
	res := common.Response{
		Status:  http.StatusOK,
		Message: "OK",
	}

	args := []string{
		c.PostForm("txID"),
		c.PostForm("walletAddress"),
		c.PostForm("balance"),
		c.PostForm("txTime"),
	}
	for _, arg := range args {
		if arg == "" {
			res.Status = http.StatusBadRequest
			res.Message = "Incorrect arguments. Expecting 4 arguments"
			c.JSON(res.Status, res)
			return
		}
	}

	response, err := fSetup.SingleInvoke("recoverFrozenMemberAccount", args)
	if err != nil {
		res.Status = http.StatusInternalServerError
		res.Message = err.Error()
	}
	if response != "200" {
		res.Status = http.StatusInternalServerError
		res.Message = response
	}
	c.JSON(res.Status, res)
}

// @Summary Get Active Queue Size
// @Description Get active queues' size
// @Tags queue
// @Accept x-www-form-urlencoded
// @Produce  json
// @Success 200 {object} common.ResponseQueueSize "OK"
// @Router /queue/count [get]
func getQueueSize(c *gin.Context) {
	res := common.ResponseQueueSize{}
	res.Results = make([]common.QueueStatus, 0)

	for _, mq := range queueList.Get() {
		res.Results = append(res.Results, common.QueueStatus{
			Id:   mq.GetId(),
			Size: mq.GetSize(),
		})
	}
	c.JSON(http.StatusOK, res)
}
