package server

import (
	"blockchain.txbooster/blockchain"
	"blockchain.txbooster/queue"
	"blockchain.txbooster/utils"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	ginSwagger "github.com/swaggo/gin-swagger"
	"github.com/swaggo/gin-swagger/swaggerFiles"
	"io/ioutil"
	"net/http"
	"strconv"

	_ "blockchain.txbooster/cmd/docs"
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

// var startTime time.Time
// var isStart bool
// var fSetup 		blockchain.FabricSetup
// func registerUser(c *gin.Context) {
//
//	if isStart {
//		startTime = time.Now()
//		isStart = false
//	}
//
//	var args []string
//
//	args = append(args, c.PostForm("memberId"))
//	args = append(args, c.PostForm("vsCode"))
//	args = append(args, c.PostForm("countryCode"))
//	args = append(args, c.PostForm("currencyCode"))
//	args = append(args, c.PostForm("memberRole"))
//	args = append(args, c.PostForm("walletAddress"))
//	args = append(args, c.PostForm("createdDate"))
//
//	//logger.Info("registerMember : ", args)
//
//
//	response, err := fSetup.Invoke("registerMember", args)
//	if err != nil {
//		fmt.Printf("Unable to invoke on the chaincode: %v\n", err)
//	} else {
//		//fmt.Printf("Response from the invoke: %s\n", response)
//	}
//
//	elapsedTime := time.Since(startTime).Nanoseconds() / 1000000
//	logger.Info("elapsedTime : ", elapsedTime)
//
//	c.JSON(http.StatusCreated, gin.H{"status": http.StatusCreated, "message": "OK"})
// }

var (
	logger        *utils.Logger
	eventListener *utils.EventListener
	messageQueue  *queue.MessageQueue
	fSetup        *blockchain.FabricSetup
)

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

// Welcome godoc
// @Summary Summary를 적어 줍니다.
// @Description 자세한 설명은 이곳에 적습니다.
// @name get-string-by-int
// @Accept  json
// @Produce  json
// @Param name path string true "User name"
// @Router /welcome/{name} [get]
// @Success 200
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
	// val, _ := strconv.Atoi(msg)

	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "message": msg})
}

func test(c *gin.Context) {

	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "message": "test"})
}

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

// @title NURI Blockchain TxBooster REST API
// @version 1.0
// @description 거래소에서 발생하는 트랜젝션을 블록체인상의 분산원장에 기록하기 위하여 거래소와의 연동에 사용되는 API 제공을 목적으로 함.

// @contact.name API Support
// @contact.email syna@nuritelecom.com

// @host localhost:8080
// @BasePath /api/v1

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
				tx.POST("/issuecoin", issueCoin)
				tx.POST("/transactionlimit", transactionLimit)
				tx.POST("/freezeaccount", freezeMemberAccount)
				tx.POST("/recoverfrozenaccount", recoverFrozenMemberAccount)
			}
			v1.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
		}
	}

	// r.POST("/transaction/registercompany", registerCompany)
	// r.POST("/transaction/registeruser", registerUser)
	// r.POST("/transaction/transfercoin", transferCoin)
	// r.POST("/transaction/issuecoin", issueCoin)
	// r.POST("/transaction/transactionlimit", transactionLimit)
	// r.GET("/transaction/getbalance", getBalance)
	r.HEAD("/", test)
	// r.POST("/transaction/freezeaccount", freezeMemberAccount)
	// r.POST("/transaction/recoverfrozenaccount", recoverFrozenMemberAccount)

	return r
}
