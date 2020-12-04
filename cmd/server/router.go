package server

import (
	"encoding/json"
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
	config        *common.Config
)

func SetupRouter(f *blockchain.FabricSetup, q *queue.QueueList, c *common.Config) *gin.Engine {
	logger = utils.NewLogger()
	config = c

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
				tx.POST("/registercompany", registerCompany)
				tx.POST("/registeruser", registerUser)
				tx.POST("/transfercoin", transferCoin)
				tx.POST("/rollback", rollback)
				tx.POST("/issuecoin", issueCoin)
				tx.POST("/issuediscounttoken", issueDiscountToken)
				tx.POST("/orderdiscounttoken", orderDiscountToken)
				tx.POST("/payment", payment)
			}

			v1.POST("/ping", ping)
			v1.GET("/pong", pong)
		}
	}
	r.HEAD("/", test)

	return r
}

// @Summary Issue Coin
// @Description Issue Coin
// @Tags transaction
// @Accept json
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
	body := struct {
		TxID          string `json:"txID"`
		WalletAddress string `json:"walletAddress"`
		Amount        string `json:"amount"`
		Balance       string `json:"balance"`
		TxTime        string `json:"txTime"`
	}{}

	err := c.BindJSON(&body)
	if err != nil {
		c.Status(http.StatusBadRequest)
		return
	}

	args := []string{
		body.TxID,
		body.WalletAddress,
		body.Amount,
		body.Balance,
		body.TxTime,
	}
	res := map[string]interface{}{
		"status":  200,
		"message": "",
	}

	for _, arg := range args { // check undefined argument
		if arg == "" {
			res["status"] = http.StatusBadRequest
			res["message"] = "Incorrect arguments. Expecting 5 arguments"
			c.JSON(res["status"].(int), res)
			return
		}
	}

	response, err := fSetup.SingleInvoke("issueCoin", args)
	if err != nil {
		logger.Error(err.Error())
		res["status"] = http.StatusInternalServerError
		res["message"] = err.Error()
		c.JSON(res["status"].(int), res)
		return
	}

	logger.Infof("tx: %v, resp: %+v", args, response)

	resJson := &gin.H{}
	if response != "" {
		err = json.Unmarshal([]byte(response), resJson)
		if err != nil {
			logger.Error(err.Error())
			res["status"] = http.StatusInternalServerError
			res["message"] = err.Error()
			c.JSON(res["status"].(int), res)
			return
		}
	}
	c.JSON(http.StatusOK, resJson)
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

// @Summary Register Company
// @Description Registration of Exchange Company member
// @Tags transaction
// @Accept json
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
	res := gin.H{
		"status": http.StatusOK,
	}
	body := struct {
		MemberId      string `json:"memberId"`
		WalletAddress string `json:"walletAddress"`
	}{}

	err := c.BindJSON(&body)
	if err != nil {
		logger.Error("[registerCompany] - " + err.Error())
		c.Status(http.StatusBadRequest)
		return
	}

	args := []string{
		body.MemberId,
		body.WalletAddress,
		"0",
		"0",
		"0",
		" ",
		"0",
	}

	response, err := fSetup.SingleInvoke("createWallet", args)
	if err != nil {
		logger.Error("[registerCompany] - " + err.Error())
		res["status"] = http.StatusInternalServerError
		res["message"] = err.Error()
		c.JSON(res["status"].(int), res)
		return
	}

	resJson := make(map[string]interface{})
	if response != "" {
		err = json.Unmarshal([]byte(response), &resJson)
		if err != nil {
			logger.Error("[registerCompany] - " + err.Error())
			res["status"] = http.StatusInternalServerError
			res["message"] = err.Error()
			c.JSON(res["status"].(int), res)
			return
		}
	}
	c.JSON(res["status"].(int), resJson)
}

// @Summary Register User
// @Description Registration of Exchange User member
// @Tags transaction
// @Accept json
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
	res := common.Response{
		Status:  http.StatusOK,
		Message: "OK",
	}

	body := struct {
		TxID          string `json:"txID"`
		MemberId      string `json:"memberId"`
		VsCode        string `json:"vsCode"`
		CountryCode   string `json:"countryCode"`
		CurrencyCode  string `json:"currencyCode"`
		MemberRole    string `json:"memberRole"`
		WalletAddress string `json:"walletAddress"`
		TxTime        string `json:"txTime"`
	}{}

	err := c.BindJSON(&body)
	if err != nil {
		logger.Error("[registerUser] - ", err.Error())
		c.Status(http.StatusBadRequest)
		return
	}

	args := []string{
		uuidStr,
		RegisterUser,
		body.TxID,
		body.MemberId,
		body.VsCode,
		body.CountryCode,
		body.CurrencyCode,
		body.MemberRole,
		body.WalletAddress,
		body.TxTime,
		"NoLimit",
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
// @Accept json
// @Produce json
// @Param txID body string true "Transaction ID"
// @Param senderWalletAddress body string true "Sender Wallet Address"
// @Param senderBalance body string true "Sender Wallet Current Balance"
// @Param receiverWalletAddress body string true "Receiver Wallet Address"
// @Param receiverBalance body string true "Receiver Wallet Current Balance"
// @Param amount body string true "Amount"
// @Param fee body string true "Fee"
// @Param txFlag body integer true "1 : TxRemittanceW2W, 2: TxSellToken, 3: TxSellElmo, 4: TxChargeHes, 5: TxRollback, 6: TxRemittanceW2C, 7: TxRemittanceC2W, 8: TxRemittanceC2C, 9:CashOut"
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
	res := common.Response{
		Status:  http.StatusOK,
		Message: "OK",
	}

	adminWalletId := config.Dex.AdminWalletId
	if adminWalletId == "" {
		adminWalletId = "elmo"
	}

	body := struct {
		TxID                  string `json:"txID"`
		SenderWalletAddress   string `json:"senderWalletAddress"`
		SenderBalance         string `json:"senderBalance"`
		ReceiverWalletAddress string `json:"receiverWalletAddress"`
		ReceiverBalance       string `json:"receiverBalance"`
		Amount                string `json:"amount"`
		Fee                   string `json:"fee"`
		TxFlag                string `json:"txFlag"`
		TxTime                string `json:"txTime"`
		FeeToGo               string `json:"feeToGo"`
	}{}

	err := c.BindJSON(&body)
	if err != nil {
		logger.Error("[transferCoin] - ", err.Error())
		c.Status(http.StatusBadRequest)
		return
	}

	if body.FeeToGo == "" {
		body.FeeToGo = adminWalletId
	}

	args := []string{
		uuidStr,
		TransferCoin,
		body.TxID,
		body.SenderWalletAddress,
		body.SenderBalance,
		body.ReceiverWalletAddress,
		body.ReceiverBalance,
		body.Amount,
		body.Fee,
		body.TxFlag,
		body.TxTime,
		body.FeeToGo,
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
// @Accept json
// @Produce json
// @Param txID body string true "Transaction ID"
// @Param senderWalletAddress body string true "Sender Wallet Address"
// @Param senderBalance body string true "Sender Wallet Current Balance"
// @Param receiverWalletAddress body string true "Receiver Wallet Address"
// @Param receiverBalance body string true "Receiver Wallet Current Balance"
// @Param amount body string true "Amount"
// @Param fee body string true "Fee"
// @Param txFlag body integer true "1 : TxRemittanceW2W, 2: TxSellToken, 3: TxSellElmo, 4: TxChargeHes, 5: TxRollback, 6: TxRemittanceW2C, 7: TxRemittanceC2W, 8: TxRemittanceC2C, 9:CashOut"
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
	adminWalletId := config.Dex.AdminWalletId
	if adminWalletId == "" {
		adminWalletId = "elmo"
	}
	body := struct {
		TxID                  string `json:"txID"`
		SenderWalletAddress   string `json:"senderWalletAddress"`
		SenderBalance         string `json:"senderBalance"`
		ReceiverWalletAddress string `json:"receiverWalletAddress"`
		ReceiverBalance       string `json:"receiverBalance"`
		Amount                string `json:"amount"`
		Fee                   string `json:"fee"`
		TxFlag                string `json:"txFlag"`
		TxTime                string `json:"txTime"`
		FeeToGo               string `json:"feeToGo"`
	}{}

	err := c.BindJSON(&body)
	if err != nil {
		logger.Error("[payment] - ", err.Error())
		c.Status(http.StatusBadRequest)
		return
	}

	if body.FeeToGo == "" {
		body.FeeToGo = adminWalletId
	}
	args := []string{
		uuidStr,
		Payment,
		body.TxID,
		body.SenderWalletAddress,
		body.SenderBalance,
		body.ReceiverWalletAddress,
		body.ReceiverBalance,
		body.Amount,
		body.Fee,
		body.TxFlag,
		body.TxTime,
		body.FeeToGo,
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
// @Accept json
// @Produce json
// @Param txID body string true "Transaction ID"
// @Param senderWalletAddress body string true "Sender Wallet Address"
// @Param receiverWalletAddress body string true "Receiver Wallet Address"
// @Param amount body string true "Amount"
// @Param fee body string true "Fee"
// @Param feeToGo body string true "Fee To Go(Admin Account/Wallet Address)"
// @Param txFlag body integer true "1 : TxRemittanceW2W, 2: TxSellToken, 3: TxSellElmo, 4: TxChargeHes, 5: TxRollback, 6: TxRemittanceW2C, 7: TxRemittanceC2W, 8: TxRemittanceC2C, 9:CashOut"
// @Param txTime body string true "Transaction time (YYYY-MM-DD HH:MM:SS.SSS)"
// @Success 200 {object} common.Response "OK"
// @Failure 400 {object} common.Response "Incorrect arguments. Expecting 10 arguments"
// @Failure 500 {object} common.Response "Internal server error"
// @Router /transaction/rollback [post]
func rollback(c *gin.Context) {
	res := common.Response{
		Status: http.StatusOK,
	}
	adminWalletId := config.Dex.AdminWalletId
	if adminWalletId == "" {
		adminWalletId = "elmo"
	}
	body := struct {
		TxID                  string `json:"txID"`
		SenderWalletAddress   string `json:"senderWalletAddress"`
		SenderBalance         string `json:"senderBalance"`
		ReceiverWalletAddress string `json:"receiverWalletAddress"`
		ReceiverBalance       string `json:"receiverBalance"`
		Amount                string `json:"amount"`
		Fee                   string `json:"fee"`
		TxFlag                string `json:"txFlag"`
		TxTime                string `json:"txTime"`
		FeeToGo               string `json:"feeToGo"`
	}{}

	err := c.BindJSON(&body)
	if err != nil {
		logger.Error("[payment] - ", err.Error())
		c.Status(http.StatusBadRequest)
		return
	}

	if body.FeeToGo == "" {
		body.FeeToGo = adminWalletId
	}
	args := []string{
		body.TxID,
		body.SenderWalletAddress,
		body.ReceiverWalletAddress,
		body.Amount,
		body.Fee,
		body.TxFlag,
		body.TxTime,
		body.FeeToGo,
	}
	for _, arg := range args {
		if arg == "" {
			res.Status = http.StatusBadRequest
			res.Message =
				fmt.Sprintf(
					"Incorrect arguments. Expecting %d aruguments.", len(args))
			c.JSON(res.Status, res.Message)
			return
		}
	}

	response, err := fSetup.SingleInvoke("rollback", args)
	if err != nil {
		logger.Error(err.Error())
		res.Status = http.StatusInternalServerError
		res.Message = err.Error()
		c.JSON(res.Status, res)
		return
	}

	logger.Infof("tx: %v, resp: %+v", args, response)

	resJson := &gin.H{}
	if response != "" {
		err = json.Unmarshal([]byte(response), resJson)
		if err != nil {
			logger.Error(err.Error())
			res.Status = http.StatusInternalServerError
			res.Message = err.Error()
			c.JSON(res.Status, res)
			return
		}
	}
	c.JSON(res.Status, res)
	return
}

func test(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "message": "test"})
	return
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

func ping(c *gin.Context) {
	args := []string{
		c.PostForm("ping"),
	}
	res := map[string]interface{}{
		"status":  200,
		"message": "",
	}

	for _, arg := range args { // check undefined argument
		if arg == "" {
			res["status"] = http.StatusBadRequest
			res["message"] = "Incorrect arguments. Expecting 5 arguments"
			c.JSON(res["status"].(int), res)
			return
		}
	}

	response, err := fSetup.SingleInvoke("ping", args)
	if err != nil {
		logger.Error(err.Error())
		res["status"] = http.StatusInternalServerError
		res["message"] = err.Error()
		c.JSON(res["status"].(int), res)
		return
	}

	logger.Infof("tx: %v, resp: %+v", args, response)

	c.JSON(http.StatusOK, response)
}

func pong(c *gin.Context) {
	key := []string{c.Query("pong")}
	res := map[string]interface{}{
		"status":  200,
		"message": "",
	}

	response, err := fSetup.SingleInvoke("pong", key)
	if err != nil {
		logger.Error(err.Error())
		res["status"] = http.StatusInternalServerError
		res["message"] = err.Error()
		c.JSON(res["status"].(int), res)
		return
	}

	logger.Infof("tx: %v, resp: %+v", key, response)

	c.JSON(http.StatusOK, response)
}
