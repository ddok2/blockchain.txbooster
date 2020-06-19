package server

import (
	"encoding/json"
	"io/ioutil"
	"net/http"
	"time"

	"blockchain.txbooster/db"
	"blockchain.txbooster/queue"
)

var (
	Active  bool
	MongoDB *db.MongoDB
)

func getHealth1() bool {
	url := "http://peer0.nuriorg.exchange.com:9443/healthz"
	req, _ := http.NewRequest("GET", url, nil)
	res, _ := http.DefaultClient.Do(req)

	if res == nil {
		return false
	}
	defer res.Body.Close()
	body, _ := ioutil.ReadAll(res.Body)
	bodyMap := make(map[string]interface{})
	err := json.Unmarshal([]byte(body), &bodyMap)

	if err != nil {
		panic(err)
	}

	if bodyMap["status"] == "OK" {
		return true
	}
	return false
}

func getHealth2() bool {
	url := "http://peer1.nuriorg.exchange.com:9443/healthz"
	req, _ := http.NewRequest("GET", url, nil)
	res, _ := http.DefaultClient.Do(req)

	if res == nil {
		return false
	}
	defer res.Body.Close()
	body, _ := ioutil.ReadAll(res.Body)
	bodyMap := make(map[string]interface{})
	err := json.Unmarshal([]byte(body), &bodyMap)

	if err != nil {
		panic(err)
	}

	if bodyMap["status"] == "OK" {
		return true
	}
	return false
}

func getHealth3() bool {
	url := "http://peer0.nflexorg.exchange.com:9443/healthz"
	req, _ := http.NewRequest("GET", url, nil)
	res, _ := http.DefaultClient.Do(req)

	if res == nil {
		return false
	}
	defer res.Body.Close()
	body, _ := ioutil.ReadAll(res.Body)
	bodyMap := make(map[string]interface{})
	err := json.Unmarshal([]byte(body), &bodyMap)

	if err != nil {
		panic(err)
	}

	if bodyMap["status"] == "OK" {
		return true
	}
	return false
}

func getHealth4() bool {
	url := "http://peer1.nflexorg.exchange.com:9443/healthz"
	req, _ := http.NewRequest("GET", url, nil)
	res, _ := http.DefaultClient.Do(req)

	if res == nil {
		return false
	}
	defer res.Body.Close()
	body, _ := ioutil.ReadAll(res.Body)
	bodyMap := make(map[string]interface{})
	err := json.Unmarshal([]byte(body), &bodyMap)

	if err != nil {
		panic(err)
	}

	if bodyMap["status"] == "OK" {
		return true
	}
	return false
}

func CheckHealth() {
	MongoDB = db.NewMongoDB()
	ticker := time.NewTicker(time.Second * 5)
	prevActive := true
	flag := true
	go func() {
		for t := range ticker.C {
			active := getHealth1()
			_ = t
			if active == false {
				Active = false
				if prevActive == true && active == false {
					flag = true
					prevActive = false
				}
				if flag {
					logger.Info("Server crashed!!!")
					flag = false
				}
			} else if active == true {

				if getHealth2() && getHealth3() && getHealth4() {
					Active = true

					if prevActive == false && active == true {
						flag = true
						prevActive = true
					}
					if flag {
						logger.Info("Server restarted!!!")
						flag = false
						messageQueue = queue.NewMessageQueue()
						txarr := MongoDB.Read()
						for _, tx := range txarr {
							messageQueue.SendMessage(tx)
						}
					}
				}
			}
		}
	}()
}
