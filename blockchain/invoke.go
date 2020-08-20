package blockchain

import (
	"bytes"
	"encoding/json"
	"fmt"
	_ "log"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/hyperledger/fabric-sdk-go/pkg/client/channel"
)

func CCTxArgs(args []string) [][]byte {
	var arr = [][]byte{}
	for i := 0; i < len(args); i++ {
		arr = append(arr, []byte(args[i]))
	}

	return arr
}

func GetGID() uint64 {
	b := make([]byte, 64)
	b = b[:runtime.Stack(b, false)]
	b = bytes.TrimPrefix(b, []byte("goroutine "))
	b = b[:bytes.IndexByte(b, ' ')]
	n, _ := strconv.ParseUint(string(b), 10, 64)
	return n
}

func (setup *FabricSetup) Invoke(fcn string, args []string) ([]map[string]string, error) {
	logger.Info("Invoke function start...")
	logger.Info("Invoke goroutine id: ", GetGID())

	eventID := args[1]

	// Add data that will be visible in the proposal, like a description of the invoke request
	transientDataMap := make(map[string][]byte)
	transientDataMap["result"] = []byte("Transient data in invoke")

	// regblkevt, blkevent, err := setup.event.RegisterBlockEvent()
	// if err != nil {
	//	return "", err
	// }
	//
	// defer setup.event.Unregister(regblkevt)

	reg, notifier, err := setup.event.RegisterChaincodeEvent(setup.ChainCodeID, eventID)
	if err != nil {
		logger.Info("eventID: ", eventID, "Error: ", err.Error())
		return nil, err
	}
	defer setup.event.Unregister(reg)

	// target := channel.WithTargetEndpoints("peer0.nuriorg.exchange.com")
	response, err := setup.client.Execute(channel.Request{ChaincodeID: setup.ChainCodeID,
		Fcn: fcn, Args: CCTxArgs(args), TransientMap: transientDataMap})

	c := make(map[string][]map[string]string)

	if err != nil {
		if strings.Contains(err.Error(), "MVCC_READ_CONFLICT") {
			_ = json.Unmarshal(response.Payload, &c)
			results, _ := c["results"]
			for _, result := range results {
				result["code"] = "11"
			}

			return results, err
		}
		return nil, err
	}

	_ = json.Unmarshal(response.Payload, &c)

	results, ok := c["results"]
	if !ok {
		return nil, fmt.Errorf("result error")
	}

	select {
	// case evt, ok := <-blkevent:
	//	if ok {
	//		logger.Info("evt.Block : ", evt.Block.String())
	//	} else {
	//		logger.Info("Error")
	//	}
	//	logger.Infof("Block Event : %v\n", evt)
	case ccEvent := <-notifier:
		_ = ccEvent
		// logger.Infof("Received CC event: %v\n", ccEvent)
	case <-time.After(time.Second * 20):
		return nil, fmt.Errorf("did NOT receive CC event for eventId(%s)", eventID)
	}

	// display response
	// for (ProposalResponse pres : responses) {
	//	String stringResponse = new String(pres.getChaincodeActionResponsePayload());
	//	JSONObject jsonObj = new JSONObject(stringResponse);
	//	JSONArray jsonArr = (JSONArray) jsonObj.get("results");
	//	for(int i = 0; i < jsonArr.length(); ++i) {
	//		log.info("status: " + jsonArr.getString(i));
	//	}
	// }

	// logger.Info("response: ", response)

	return results, nil

}

func (setup *FabricSetup) SingleInvoke(fcn string, args []string) (string, error) {
	logger.Info("Invoke function start...")
	logger.Info("Invoke goroutine id: ", GetGID())

	// Add data that will be visible in the proposal, like a description of the invoke request
	transientDataMap := make(map[string][]byte)
	transientDataMap["result"] = []byte("Transient data in invoke")

	// regblkevt, blkevent, err := setup.event.RegisterBlockEvent()
	// if err != nil {
	//	return "", err
	// }
	//
	// defer setup.event.Unregister(regblkevt)

	// reg, notifier, err := setup.event.RegisterChaincodeEvent(setup.ChainCodeID, eventID)
	// if err != nil {
	//	return nil, err
	// }
	// defer setup.event.Unregister(reg)

	target := channel.WithTargetEndpoints("peer0.nuriorg.exchange.com")
	response, err := setup.client.Execute(channel.Request{ChaincodeID: setup.ChainCodeID,
		Fcn: fcn, Args: CCTxArgs(args), TransientMap: transientDataMap}, target)
	if err != nil {
		return "11", err
	}

	c := make(map[string]string)
	_ = json.Unmarshal(response.Payload, &c)
	results, ok := c["results"]
	if !ok {
		if response.ChaincodeStatus == 200 {
			return "OK", nil
		}
		return "500", fmt.Errorf("result error")
	}

	// select {
	// //case evt, ok := <-blkevent:
	// //	if ok {
	// //		logger.Info("evt.Block : ", evt.Block.String())
	// //	} else {
	// //		logger.Info("Error")
	// //	}
	// //	logger.Infof("Block Event : %v\n", evt)
	// case ccEvent := <-notifier:
	//	_ = ccEvent
	//	//logger.Infof("Received CC event: %v\n", ccEvent)
	// case <-time.After(time.Second * 20):
	//	return nil, fmt.Errorf("did NOT receive CC event for eventId(%s)", eventID)
	// }

	return results, nil

}
