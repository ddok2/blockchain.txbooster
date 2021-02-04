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
	"blockchain.txbooster/model"
	"blockchain.txbooster/queue"
	"blockchain.txbooster/utils"
	"github.com/gin-contrib/gzip"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	ginSwagger "github.com/swaggo/gin-swagger"
	"github.com/swaggo/gin-swagger/swaggerFiles"
)

const (
	constRegisterUser = "1"
	constTransferCoin = "2"
	contPayment       = "4"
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
		v2 := api.Group(`/v2`)
		{
			v2.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
			v2.GET("/queue/count", getQueueSize)

			v2.POST("/wallet", createWallet)

			v2.POST("/user", createUser)
			v2.PUT("/user", updateUser)

			v2.POST("/issue", issueCoin)
			v2.POST("/trade", transferCoin)
			v2.POST("/trade/rollback", rollback)
			v2.POST("/payment", payment)

			discount := v2.Group("/discount")
			{
				discount.POST("/issue", issueDiscountToken)
				discount.POST("/order", orderDiscountToken)
			}

			kiosk := v2.Group("/kiosk")
			{
				kiosk.POST("/", createKiosk)
				kiosk.PUT("/", updateKiosk)
				kiosk.POST("/contract", createKioskContract)
				kiosk.PUT("/contract", updateKioskContract)

			}

			t := v2.Group("/test")
			{
				t.POST("/ping", ping)
				t.GET("/pong", pong)
			}
		}
	}
	r.HEAD("/", root)

	return r
}

// @Summary Issue Coin
// @Description Issue Coin
// @Tags issue
// @Accept json
// @Produce  json
// @Param txID body string true "Transaction ID"
// @Param walletAddress body string true "Target Wallet address"
// @Param amount body string true "Amount"
// @Param balance body string true "Balance"
// @Param txTime query string true "transaction time (2006-01-02T15:04:05.000Z)"
// @Success 200 {object} common.Response "OK"
// @Failure 400 {object} common.Response "Incorrect arguments. Expecting 4 arguments"
// @Failure 421 {object} common.Response "Retrieve error"
// @Failure 436 {object} common.Response "Account not found"
// @Failure 452 {object} common.Response "Duplicate transaction ID"
// @Failure 462 {object} common.Response "Incorrect balance"
// @Failure 500 {object} common.Response "Internal server error"
// @Router /issuecoin [post]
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

// @Summary Issue Discount Token
// @Description Issue Discount Token
// @Tags discount
// @Accept json
// @Produce json
// @Param tx_id body string true "Transaction ID"
// @Param token_id body string true "Token ID"
// @Param issuer_id body string true "Issuer Wallet ID"
// @Param amount body string true "Amount"
// @Param maturity_date body string true "Maturity date"
// @Param discount_rate body string true "Discount Token Rate"
// @Param dt_wallet_id body string true "Discount Wallet ID"
// @Param tx_time body string false "Transaction Time (2006-01-02T15:04:05.000Z)"
// @Success 200 {object} common.Response "OK"
// @Failure 400 {object} common.Response "Incorrect arguments."
// @Failure 452 {object} common.Response "Duplicate transaction ID"
// @Failure 500 {object} common.Response "Internal server error"
// @Router /discount/issue [post]
func issueDiscountToken(c *gin.Context) {
	b := struct {
		TxId         string `json:"tx_id"`
		TokenId      string `json:"token_id"`
		IssuerId     string `json:"issuer_id"`
		Amount       string `json:"amount"`
		MaturityDate string `json:"maturity_date"`
		DiscountRate string `json:"discount_rate"`
		DtWalletId   string `json:"dt_wallet_id"`
		TxTime       string `json:"tx_time"`
	}{}

	err := c.BindJSON(&b)
	if err != nil {
		c.Status(http.StatusBadRequest)
		return
	}

	maturityDate, err := utils.UtcDateStringToUnixTimeString(b.MaturityDate)
	if err != nil {
		c.Status(http.StatusBadRequest)
		return
	}
	txTime, err := utils.UtcDateStringToUnixTimeString(b.TxTime)
	if err != nil {
		c.Status(http.StatusBadRequest)
		return
	}

	args := []string{
		b.TxId,
		b.TokenId,
		b.IssuerId,
		b.Amount,
		maturityDate,
		b.DiscountRate,
		b.DtWalletId,
		txTime,
	}

	for _, arg := range args {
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

// @Summary Order Discount Token
// @Description Order Discount Token
// @Tags discount
// @Accept json
// @Produce json
// @Param tx_id body string true "Transaction ID"
// @Param buyer_wallet_address body string true "Buyer Wallet ID"
// @Param buyer_balance body string true "Buyer Balance"
// @Param buyer_dt_wallet_id body string true "Buyer Discount Wallet ID"
// @Param buyer_dt_wallet_balance body string true "Buyer Discount Balance"
// @Param seller_wallet_address body string true "Seller Wallet ID"
// @Param seller_balance body string true "Seller Balance"
// @Param seller_dt_wallet_id body string true "Seller Discount Wallet ID"
// @Param seller_dt_wallet_balance body string true "Seller Discount Wallet Balance"
// @Param token_id body string true "Token ID"
// @Param amount body string true "Amount"
// @Param discount_rate body string true "Discount Token Rate"
// @Param fee body string true "Fee"
// @Param payment_method body string true "Payment Method"
// @Param price body string true "Price"
// @Param tx_time body string false "Transaction Time (2006-01-02T15:04:05.000Z)"
// @Success 200 {object} common.Response "OK"
// @Failure 400 {object} common.Response "Incorrect arguments."
// @Failure 452 {object} common.Response "Duplicate transaction ID"
// @Failure 500 {object} common.Response "Internal server error"
// @Router /discount/order [post]
func orderDiscountToken(c *gin.Context) {
	b := struct {
		TxId                  string `json:"tx_id"`
		BuyerWalletAddress    string `json:"buyer_wallet_address"`
		BuyerBalance          string `json:"buyer_balance"`
		BuyerDTWalletID       string `json:"buyer_dt_wallet_id"`
		BuyerDTWalletBalance  string `json:"buyer_dt_wallet_balance"`
		SellerWalletAddress   string `json:"seller_wallet_address"`
		SellerBalance         string `json:"seller_balance"`
		SellerDTWalletID      string `json:"seller_dt_wallet_id"`
		SellerDTWalletBalance string `json:"seller_dt_wallet_balance"`
		TokenID               string `json:"token_id"`
		Amount                string `json:"amount"`
		DiscountRate          string `json:"discount_rate"`
		Fee                   string `json:"fee"`
		PaymentMethod         string `json:"payment_method"`
		Price                 string `json:"price"`
		TxTime                string `json:"tx_time"`
	}{}

	err := c.BindJSON(&b)
	if err != nil {
		c.Status(http.StatusBadRequest)
		return
	}

	txTime, err := utils.UtcDateStringToUnixTimeString(b.TxTime)
	if err != nil {
		c.Status(http.StatusBadRequest)
		return
	}

	args := []string{
		b.TxId,
		b.BuyerWalletAddress,
		b.BuyerBalance,
		b.BuyerDTWalletID,
		b.BuyerDTWalletBalance,
		b.SellerWalletAddress,
		b.SellerBalance,
		b.SellerDTWalletID,
		b.SellerDTWalletBalance,
		b.TokenID,
		b.Amount,
		b.DiscountRate,
		b.Fee,
		b.PaymentMethod,
		b.Price,
		txTime,
	}

	for _, arg := range args {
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

// @Summary Create User
// @Description Create User
// @Tags user
// @Accept json
// @Produce json
// @Param user_id body string true "User ID"
// @Param email_address body string true "Email Address"
// @Param email_verified body string true "Email Verified"
// @Param password body string true "Password"
// @Param first_name body string false "First Name"
// @Param last_name body string false "Last Name"
// @Param card_id body string false "Card ID"
// @Param cert_id body string false "Cert ID"
// @Param profile_file_path body string false "Profile File Path"
// @Param role body string false "Role"
// @Param gender body string false "Gender"
// @Param country body string false "Country"
// @Param state body string false "State"
// @Param city body string false "City"
// @Param street_address body string false "Street Address"
// @Param detail_address body string false "Detail Address"
// @Param post_code body string false "Post Code"
// @Param birthday body string false "Birthday"
// @Param birth_place body string false "Birth Place"
// @Param status body string false "Status"
// @Param kyc_code body string false "KYC Code"
// @Param type body string false "Type"
// @Param company_id body string false "Company ID"
// @Param creator_id body string false "Creator ID"
// @Param created_time body string true "Created Time (2006-01-02T15:04:05.000Z)"
// @Success 201 {object} model.User "Created"
// @Failure 400 {object} common.Response "Incorrect arguments."
// @Failure 500 {object} common.Response "Internal server error"
// @Router /user [post]
func createUser(c *gin.Context) {
	body := &model.User{}

	if err := c.BindJSON(body); err != nil {
		logger.Error(err.Error())
		c.JSON(
			http.StatusBadRequest,
			gin.H{"message": err.Error()})
		return
	}

	raw := body.ToArrayString()
	logger.Infof("[createUser] req: %v", raw)

	res, err := fSetup.SingleInvoke("createUser", raw)
	if err != nil {
		logger.Error(err.Error())
		c.JSON(
			http.StatusInternalServerError,
			gin.H{"message": err.Error()})
		return
	}

	logger.Infof("[createUser] res: %v", res)

	resJson := &model.User{}
	if err = json.Unmarshal([]byte(res), resJson); err != nil {
		logger.Error(err.Error())
		c.JSON(http.StatusCreated, res)
		return
	}
	c.JSON(http.StatusCreated, resJson)
}

// @Summary Update User
// @Description Update User
// @Tags user
// @Accept json
// @Produce json
// @Param user_id body string true "User ID"
// @Param email_address body string true "Email Address"
// @Param email_verified body string true "Email Verified"
// @Param password body string true "Password"
// @Param first_name body string false "First Name"
// @Param last_name body string false "Last Name"
// @Param card_id body string false "Card ID"
// @Param cert_id body string false "Cert ID"
// @Param profile_file_path body string false "Profile File Path"
// @Param role body string false "Role"
// @Param gender body string false "Gender"
// @Param country body string false "Country"
// @Param state body string false "State"
// @Param city body string false "City"
// @Param street_address body string false "Street Address"
// @Param detail_address body string false "Detail Address"
// @Param post_code body string false "Post Code"
// @Param birthday body string false "Birthday"
// @Param birth_place body string false "Birth Place"
// @Param status body string false "Status"
// @Param kyc_code body string false "KYC Code"
// @Param type body string false "Type"
// @Param company_id body string false "Company ID"
// @Param creator_id body string false "Creator ID"
// @Param created_time body string true "Created Time (2006-01-02T15:04:05.000Z)"
// @Success 201 {object} model.User "Created"
// @Failure 400 {object} common.Response "Incorrect arguments."
// @Failure 500 {object} common.Response "Internal server error"
// @Router /user [put]
func updateUser(c *gin.Context) {
	body := &model.User{}
	if err := c.BindJSON(body); err != nil {
		logger.Error(err.Error())
		c.JSON(
			http.StatusBadRequest,
			gin.H{"message": err.Error()})
		return
	}

	raw := body.ToArrayString()
	logger.Infof("[updateUser] req: %v", raw)

	res, err := fSetup.SingleInvoke("updateUser", raw)
	if err != nil {
		logger.Error(err.Error())
		c.JSON(
			http.StatusInternalServerError,
			gin.H{"message": err.Error()})
		return
	}

	logger.Infof("[updateUser] res: %v", res)

	resJson := &model.User{}
	if err = json.Unmarshal([]byte(res), resJson); err != nil {
		logger.Error(err.Error())
		c.JSON(http.StatusOK, res)
		return
	}
	c.JSON(http.StatusOK, resJson)
}

// @Summary Register Wallet
// @Description Registration of Wallet
// @Tags wallet
// @Accept json
// @Produce json
// @Param wallet_id body string true "Wallet ID"
// @Param balance body string true "Wallet Balance"
// @Param user_id body string true "User ID"
// @Param user_name body string true "User Name"
// @Param wallet_status body string true "Wallet status"
// @Param created body string true "Created Date (2006-01-02T15:04:05.000Z)"
// @Param token_id body string true "Token ID"
// @Param token_type body string true "Token Type"
// @Param token_name body string true "Token Name"
// @Param discount_wallet_id body string false "Wallet Address"
// @Param token_status body string false "Discount Token Status"
// @Param activity_status body string false "Discount Activity Status"
// @Param discount_rate body string false "Discount Rate"
// @Param order_date body string false "Discount Order Date (2006-01-02T15:04:05.000Z)"
// @Success 200 {object} common.Response "OK"
// @Failure 400 {object} common.Response "Incorrect arguments."
// @Failure 420 {object} common.Response "Already registered"
// @Failure 421 {object} common.Response "Retrieve member error"
// @Failure 452 {object} common.Response "Duplicate transaction ID"
// @Failure 500 {object} common.Response "Internal server error"
// @Router /wallet [post]
func createWallet(c *gin.Context) {
	uuidStr := uuid.Must(uuid.NewUUID()).String()
	res := common.Response{
		Status:  http.StatusOK,
		Message: "OK",
	}

	b := struct {
		WalletId         string `json:"wallet_id"`
		Balance          string `json:"balance"`
		UserId           string `json:"user_id"`
		UserName         string `json:"user_name"`
		WalletStatus     string `json:"wallet_status"`
		Created          string `json:"created"`
		CreatorId        string `json:"creator_id"`
		TokenId          string `json:"token_id"`
		TokenType        string `json:"token_type"`
		TokenName        string `json:"token_name"`
		DiscountWalletId string `json:"discount_wallet_id"`
		TokenStatus      string `json:"token_status"`
		ActivityStatus   string `json:"activity_status"`
		DiscountRate     string `json:"discount_rate"`
		OrderDate        string `json:"order_date"`
	}{}

	err := c.BindJSON(&b)
	if err != nil {
		logger.Error("[createWallet] - ", err.Error())
		c.Status(http.StatusBadRequest)
		return
	}

	created, err := utils.UtcDateStringToUnixTimeString(b.Created)
	if err != nil {
		logger.Error("[createWallet] - ", err.Error())
		c.Status(http.StatusBadRequest)
		return
	}

	args := []string{
		uuidStr,
		constRegisterUser,
		b.WalletId,
		b.Balance,
		b.UserId,
		b.UserName,
		b.WalletStatus,
		created,
		b.CreatorId,
		b.TokenId,
		b.TokenType,
		b.TokenName,
		b.DiscountWalletId,
		b.TokenStatus,
		b.ActivityStatus,
		b.DiscountRate,
	}

	if b.OrderDate != "" {
		order, err := utils.UtcDateStringToUnixTimeString(b.OrderDate)
		if err != nil {
			logger.Error("[createWallet] - ", err.Error())
			c.Status(http.StatusBadRequest)
			return
		}
		args = append(args, order)
	} else {
		args = append(args, "")
	}

	tx := strings.Join(args, ",")

	queueList.SelectMessageQueue(args).SendMessage(tx)
	result := make(chan string)

	eventListener.RegisterEvent(uuidStr, result)
	defer eventListener.DeregisterEvent(uuidStr, result)

	msg := <-result

	logger.Info("[createWallet] - tx : ", tx, ", resp : ", msg)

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
// @Tags trade
// @Accept json
// @Produce json
// @Param txID body string true "Transaction ID"
// @Param senderWalletAddress body string true "Sender Wallet Address"
// @Param senderBalance body string true "Sender Wallet Current Balance"
// @Param receiverWalletAddress body string true "Receiver Wallet Address"
// @Param receiverBalance body string true "Receiver Wallet Current Balance"
// @Param amount body string true "Amount"
// @Param fee body string true "Fee"
// @Param txFlag body integer true "1 : TxRemittanceW2W, 2: TxSellToken, 3: TxSellElmo, 4: TxChargeHes, 6: TxRemittanceW2C, 7: TxRemittanceC2W, 8: TxRemittanceC2C, 9:CashOut"
// @Param txTime body string true "Transaction time (2006-01-02T15:04:05.000Z)"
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
// @Router /trade [post]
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
		constTransferCoin,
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
			res.Message = "Incorrect arguments."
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
// @Tags payment
// @Accept json
// @Produce json
// @Param txID body string true "Transaction ID"
// @Param senderWalletAddress body string true "Sender Wallet Address"
// @Param senderBalance body string true "Sender Wallet Current Balance"
// @Param receiverWalletAddress body string true "Receiver Wallet Address"
// @Param receiverBalance body string true "Receiver Wallet Current Balance"
// @Param amount body string true "Amount"
// @Param fee body string true "Fee"
// @Param txFlag body integer true "1 : TxRemittanceW2W, 2: TxSellToken, 3: TxSellElmo, 4: TxChargeHes, 6: TxRemittanceW2C, 7: TxRemittanceC2W, 8: TxRemittanceC2C, 9:CashOut"
// @Param txTime body string true "Transaction time (2006-01-02T15:04:05.000Z)"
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
// @Router /payment [post]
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
		contPayment,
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
// @Tags trade
// @Accept json
// @Produce json
// @Param txID body string true "Transaction ID"
// @Param senderWalletAddress body string true "Sender Wallet Address"
// @Param receiverWalletAddress body string true "Receiver Wallet Address"
// @Param amount body string true "Amount"
// @Param fee body string true "Fee"
// @Param feeToGo body string true "Fee To Go(Admin Account/Wallet Address)"
// @Param txFlag body integer true "Must valued to 5, 5 means TxRollback"
// @Param txTime body string true "Transaction time (2006-01-02T15:04:05.000Z)"
// @Success 200 {object} common.Response "OK"
// @Failure 400 {object} common.Response "Incorrect arguments. Expecting 10 arguments"
// @Failure 500 {object} common.Response "Internal server error"
// @Router /trade/rollback [post]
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
		"5",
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

// @Summary Create Kiosk
// @Description Create Kiosk
// @Tags kiosk
// @Accept json
// @Produce json
// @Param kiosk_id body string true "Kiosk ID"
// @Param model_id body string true "Model ID"
// @Param controller_id body string true "Controller ID"
// @Param status body string true "Kiosk Status"
// @Param created body string true "Created Time (2006-01-02T15:04:05.000Z)"
// @Param status_date body string true "Status Date (2006-01-02)"
// @Success 201 {object} model.Kiosk "Created"
// @Failure 400 {object} common.Response "Incorrect arguments."
// @Failure 500 {object} common.Response "Internal server error"
// @Router /kiosk [post]
func createKiosk(c *gin.Context) {
	body := new(model.Kiosk)

	err := c.BindJSON(body)
	if err != nil {
		c.Status(http.StatusBadRequest)
		return
	}

	raw, err := body.ToArrayRawString()
	if err != nil {
		logger.Error(err.Error())
		c.JSON(
			http.StatusBadRequest,
			gin.H{"message": err.Error()})
		return
	}

	logger.Infof("[createKiosk] req: %v", raw)

	res, err := fSetup.SingleInvoke("createKiosk", raw)
	if err != nil {
		logger.Error(err.Error())
		c.JSON(
			http.StatusInternalServerError,
			gin.H{"message": err.Error()})
		return
	}

	logger.Infof("[createKiosk] res: %v", res)

	resJson := &model.KioskResponse{}
	err = json.Unmarshal([]byte(res), resJson)
	if err != nil {
		logger.Error(err.Error())
		c.JSON(http.StatusCreated, res)
		return
	}
	c.JSON(http.StatusCreated, resJson)
}

// @Summary Update Kiosk
// @Description Update Kiosk
// @Tags kiosk
// @Accept json
// @Produce json
// @Param kiosk_id body string true "Kiosk ID"
// @Param model_id body string true "Model ID"
// @Param controller_id body string true "Controller ID"
// @Param status body string true "Kiosk Status"
// @Param created body string true "Created Time (2006-01-02T15:04:05.000Z)"
// @Param status_date body string true "Status Date (2006-01-02)"
// @Success 201 {object} model.Kiosk "Created"
// @Failure 400 {object} common.Response "Incorrect arguments."
// @Failure 500 {object} common.Response "Internal server error"
// @Router /kiosk [put]
func updateKiosk(c *gin.Context) {
	body := &model.Kiosk{}
	if err := c.BindJSON(body); err != nil {
		logger.Error(err.Error())
		c.Status(http.StatusBadRequest)
		return
	}

	raw, err := body.ToArrayRawString()
	if err != nil {
		logger.Error(err.Error())
		c.JSON(
			http.StatusBadRequest,
			gin.H{"message": err.Error()})
		return
	}

	logger.Infof("[updateKiosk] req: %v", raw)

	res, err := fSetup.SingleInvoke("updateKiosk", raw)
	if err != nil {
		logger.Error(err.Error())
		c.JSON(
			http.StatusInternalServerError,
			gin.H{"message": err.Error()})
		return
	}
	logger.Infof("[updateKiosk] res: %v", res)

	resJson := &model.KioskResponse{}
	if err = json.Unmarshal([]byte(res), resJson); err != nil {
		logger.Error(err.Error())
		c.JSON(http.StatusOK, res)
		return
	}
	c.JSON(http.StatusOK, resJson)
}

// @Summary Create Kiosk Contract
// @Description Create Kiosk Contract
// @Tags kiosk
// @Accept json
// @Produce json
// @Param contract_code body string true "Kiosk Contract Code"
// @Param kiosk_id body string true "Kiosk ID"
// @Param region body string false "Region"
// @Param file_name body string false "File Name"
// @Param file_path body string false "File Path"
// @Param commission body string false "Commission"
// @Param sale_price body string false "Sale Price"
// @Param sale_date body string false "Sale Date"
// @Param owner_id body string false "Owner ID"
// @Param owner_name body string false "Owner Name"
// @Param owner_phone_no body string false "Owner Phone Number"
// @Param owner_wallet_id body string false "Owner Wallet ID"
// @Param operator_id body string false "Operator ID"
// @Param operator_name body string false "Operator Name"
// @Param operator_phone_no body string false "Operator Phone Number"
// @Param operator_wallet_id body string false "Operator Wallet ID"
// @Param type body string true "Kiosk Contract Type"
// @Param status body string true "Kiosk Contract Status"
// @Param created body string true "Created Time (2006-01-02T15:04:05.000Z)"
// @Param creator_id body string false "Creator ID"
// @Param creator_name body string false "Creator Name"
// @Param updated body string true "Update Date (2006-01-02T15:04:05.000Z)"
// @Param updater_id body string false "Updater ID"
// @Param updater_name body string false "Updater Name"
// @Param reason body string true "Update Reason"
// @Success 201 {object} model.KioskContract "Created"
// @Failure 400 {object} common.Response "Incorrect arguments."
// @Failure 500 {object} common.Response "Internal server error"
// @Router /kiosk/contract [post]
func createKioskContract(c *gin.Context) {
	body := &model.KioskContract{}
	if err := c.BindJSON(body); err != nil {
		logger.Error(err.Error())
		c.Status(http.StatusBadRequest)
		return
	}

	raw, err := body.ToArrayRawString()
	if err != nil {
		logger.Error(err.Error())
		c.JSON(
			http.StatusBadRequest,
			gin.H{"message": err.Error()})
		return

	}
	logger.Infof("[createKioskContract] req: %v", raw)

	res, err := fSetup.SingleInvoke("createKioskContract", raw)
	if err != nil {
		logger.Error(err.Error())
		c.JSON(
			http.StatusInternalServerError,
			gin.H{"message": err.Error()})
		return
	}
	logger.Infof("[createKioskContract] res: %v", res)

	resJson := &model.KioskContractResponse{}
	if err = json.Unmarshal([]byte(res), resJson); err != nil {
		logger.Error(err.Error())
		c.JSON(http.StatusOK, res)
		return
	}
	c.JSON(http.StatusCreated, resJson)
}

// @Summary Update Kiosk Contract
// @Description Update Kiosk Contract
// @Tags kiosk
// @Accept json
// @Produce json
// @Param contract_code body string true "Kiosk Contract Code"
// @Param kiosk_id body string true "Kiosk ID"
// @Param region body string false "Region"
// @Param file_name body string false "File Name"
// @Param file_path body string false "File Path"
// @Param commission body string false "Commission"
// @Param sale_price body string false "Sale Price"
// @Param sale_date body string false "Sale Date"
// @Param owner_id body string false "Owner ID"
// @Param owner_name body string false "Owner Name"
// @Param owner_phone_no body string false "Owner Phone Number"
// @Param owner_wallet_id body string false "Owner Wallet ID"
// @Param operator_id body string false "Operator ID"
// @Param operator_name body string false "Operator Name"
// @Param operator_phone_no body string false "Operator Phone Number"
// @Param operator_wallet_id body string false "Operator Wallet ID"
// @Param type body string true "Kiosk Contract Type"
// @Param status body string true "Kiosk Contract Status"
// @Param created body string true "Created Time (2006-01-02T15:04:05.000Z)"
// @Param creator_id body string false "Creator ID"
// @Param creator_name body string false "Creator Name"
// @Param updated body string true "Update Date (2006-01-02T15:04:05.000Z)"
// @Param updater_id body string false "Updater ID"
// @Param updater_name body string false "Updater Name"
// @Param reason body string true "Update Reason"
// @Success 200 {object} model.KioskContract "OK"
// @Failure 400 {object} common.Response "Incorrect arguments."
// @Failure 500 {object} common.Response "Internal server error"
// @Router /kiosk/contract [put]
func updateKioskContract(c *gin.Context) {
	body := &model.KioskContract{}
	if err := c.BindJSON(body); err != nil {
		logger.Error(err.Error())
		c.Status(http.StatusBadRequest)
		return
	}
	raw, err := body.ToArrayRawString()
	if err != nil {
		logger.Error(err.Error())
		c.JSON(
			http.StatusBadRequest,
			gin.H{"message": err.Error()})
		return

	}
	logger.Infof("[updateKioskContract] req: %v", raw)

	res, err := fSetup.SingleInvoke("updateKioskContract", raw)
	if err != nil {
		logger.Error(err.Error())
		c.JSON(
			http.StatusInternalServerError,
			gin.H{"message": err.Error()})
		return
	}
	logger.Infof("[updateKioskContract] res: %v", res)

	resJson := &model.KioskContractResponse{}
	if err = json.Unmarshal([]byte(res), resJson); err != nil {
		logger.Error(err.Error())
		c.JSON(http.StatusOK, res)
		return
	}
	c.JSON(http.StatusOK, resJson)
}

func root(c *gin.Context) {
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
