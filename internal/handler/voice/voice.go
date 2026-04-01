package voice

import (
	"encoding/json"
	"fmt"
	"n9e-callback/internal/aggregation"
	"n9e-callback/internal/config"
	"n9e-callback/internal/utils/zaplog"

	aliopenapi "github.com/alibabacloud-go/darabonba-openapi/v2/client"
	alivms "github.com/alibabacloud-go/dyvmsapi-20170525/v5/client"
	alirpc "github.com/alibabacloud-go/tea-rpc/client"
	aliutil "github.com/alibabacloud-go/tea-utils/v2/service"
	alitea "github.com/alibabacloud-go/tea/tea"
	alicredential "github.com/aliyun/credentials-go/credentials"
	"github.com/gofiber/fiber/v2"
	"github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common"
	"github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/errors"
	"github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/profile"
	vms "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/vms/v20200902"
)

const (
	TencentVoiceEndpoint = "vms.tencentcloudapi.com"
	AliVoiceEndpoint     = "dyvmsapi.aliyuncs.com"
)

// VoiceRequest 定义了夜莺发送给 callback 的语音告警请求结构
type VoiceRequest struct {
	TencentCalledNumber     string                 `json:"TencentCalledNumber"`
	TencentTemplateId       string                 `json:"TencentTemplateId"`
	TencentTemplateParamSet []string               `json:"TencentTemplateParamSet"`
	TencentVoiceSdkAppid    string                 `json:"TencentVoiceSdkAppid"`
	AliCalledNumber         string                 `json:"AliCalledNumber"`
	AliTtsCode              string                 `json:"AliTtsCode"`
	AliTtsParam             map[string]string      `json:"AliTtsParam"`
	AlertEvent              aggregation.AlertEvent `json:"AlertEvent"`
}

func Send(c *fiber.Ctx) error {
	zaplog.Logger.Infof("Received voice event: %s", c.Body())
	var voiceReq VoiceRequest
	if err := c.BodyParser(&voiceReq); err != nil {
		zaplog.Logger.Errorf("Failed to parse voice request body: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"msg": "Invalid voice request body"})
	}

	// 使用手机号作为聚合目标，使用阿里手机号，当发送语音告警时，腾讯的手机号+86
	phoneNumber := voiceReq.AliCalledNumber

	if phoneNumber == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"msg": "Phone number not found in request"})
	}

	for _, event := range voiceReq.AlertEvent {
		aggKey := aggregation.AggregationKey{
			RuleName:       event.RuleName,
			Severity:       event.Severity,
			IsRecovered:    event.IsRecovered,
			ChannelType:    "voice",
			DispatchTarget: phoneNumber,
		}
		aggregation.Aggregator.Add(aggKey, event)
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{"msg": "Voice alert received and queued for aggregation"})
}

func SendAggregated(phoneNumber string, events []aggregation.AlertEventItem) error {
	if len(events) == 0 {
		return nil
	}

	// 为语音告警生成聚合后的 TTS 内容
	// 由于语音告警通常字数有限制，我们只发送一个概括信息
	status := events[0].IsRecovered
	if status {
		zaplog.Logger.Info("告警恢复，不需要发送语音通知")
		return nil
	}
	content := events[0].Annotations["Voice_Content"]
	if content == "" {
		if events[0].RuleNote != "" {
			content = fmt.Sprintf("%s，合计%d条告警", events[0].RuleNote, len(events))
		} else {
			content = fmt.Sprintf("没有说明信息，合计%d条告警", len(events))
		}
	}

	// 构造语音发送所需的参数对象 (复用之前的 AlertEvent 结构体，但这里作为内部发送参数)
	// 这里我们需要一些默认配置，或者从第一个请求中保留的配置
	// 为了简化，我们直接调用底层的发送函数

	// 腾讯云
	tencentPhoneNumber := fmt.Sprintf("+86%s", phoneNumber)
	tencentBody := VoiceRequest{
		TencentCalledNumber:     tencentPhoneNumber,
		TencentTemplateId:       config.ProvidersConfig.Voice.Tencent.TemplateID,
		TencentTemplateParamSet: []string{"", getSeverityName(events[0].Severity), content},
		TencentVoiceSdkAppid:    config.ProvidersConfig.Voice.Tencent.VoiceSdkAppid,
	}

	// 阿里云
	aliBody := VoiceRequest{
		AliCalledNumber: phoneNumber,
		AliTtsCode:      config.ProvidersConfig.Voice.Ali.TtsCode,
		AliTtsParam: map[string]string{
			"severity": getSeverityName(events[0].Severity),
			"info":     content,
		},
	}

	err := sendToTencent(tencentBody)
	if err != nil {
		zaplog.Logger.Errorf("Failed to send aggregated tencent voice: %v", err)
		err = sendToAli(aliBody)
		if err != nil {
			zaplog.Logger.Errorf("Failed to send aggregated ali voice: %v", err)
		}
	}

	return nil
}

func getSeverityName(severity int) string {
	switch severity {
	case 1:
		return "一级"
	case 2:
		return "二级"
	case 3:
		return "三级"
	default:
		return "紧急"
	}
}

func sendToTencent(body VoiceRequest) error {
	credential := common.NewCredential(
		config.ProvidersConfig.Voice.Tencent.SecretID,
		config.ProvidersConfig.Voice.Tencent.SecretKey,
	)
	cpf := profile.NewClientProfile()
	cpf.HttpProfile.ReqMethod = "POST"
	cpf.HttpProfile.ReqTimeout = 5
	cpf.HttpProfile.Endpoint = TencentVoiceEndpoint

	client, _ := vms.NewClient(credential, config.ProvidersConfig.Voice.Tencent.Region, cpf)
	request := vms.NewSendTtsVoiceRequest()
	request.TemplateId = common.StringPtr(body.TencentTemplateId)
	request.TemplateParamSet = common.StringPtrs(body.TencentTemplateParamSet)
	request.CalledNumber = common.StringPtr(body.TencentCalledNumber)
	request.VoiceSdkAppid = common.StringPtr(body.TencentVoiceSdkAppid)
	request.PlayTimes = common.Uint64Ptr(2)
	request.SessionContext = common.StringPtr("tc-ops-n9e-alert")
	response, err := client.SendTtsVoice(request)
	if _, ok := err.(*errors.TencentCloudSDKError); ok {
		zaplog.Logger.Errorf("failed to send tencent voice, error: %s", err.Error())
		return err
	}
	if err != nil {
		zaplog.Logger.Errorf("server internal error: %s", err.Error())
		return err
	}
	zaplog.Logger.Infof("tencent callId: %s, requestId: %s", *response.Response.SendStatus.CallId, *response.Response.RequestId)
	return nil
}

func sendToAli(body VoiceRequest) error {
	conf := new(alirpc.Config)
	conf.SetAccessKeyId(config.ProvidersConfig.Voice.Ali.SecretID).
		SetAccessKeySecret(config.ProvidersConfig.Voice.Ali.SecretKey).
		SetRegionId(config.ProvidersConfig.Voice.Ali.Region).
		SetEndpoint(AliVoiceEndpoint)
	credentialConfig := &alicredential.Config{
		Type:            alitea.String("access_key"),
		AccessKeyId:     conf.AccessKeyId,
		AccessKeySecret: conf.AccessKeySecret,
		SecurityToken:   conf.SecurityToken,
	}
	credential, err := alicredential.NewCredential(credentialConfig)
	if err != nil {
		zaplog.Logger.Errorf("failed to create ali credential: %s", err.Error())
		return err
	}
	vmsconf := &aliopenapi.Config{
		Credential: credential,
	}
	vmsconf.Endpoint = alitea.String(AliVoiceEndpoint)
	client, err := alivms.NewClient(vmsconf)
	if err != nil {
		zaplog.Logger.Errorf("failed to create ali client: %s", err.Error())
		return err
	}
	ttsParam, err := json.Marshal(body.AliTtsParam)
	singleCallByTtsRequest := &alivms.SingleCallByTtsRequest{
		CalledNumber: alitea.String(body.AliCalledNumber),
		TtsCode:      alitea.String(body.AliTtsCode),
		PlayTimes:    alitea.Int32(2),
		TtsParam:     alitea.String(string(ttsParam)),
	}
	runtime := &aliutil.RuntimeOptions{}
	resp, err := client.SingleCallByTtsWithOptions(singleCallByTtsRequest, runtime)
	if err != nil {
		zaplog.Logger.Errorf("failed to send ali voice: %s", err.Error())
		return err
	}
	zaplog.Logger.Infof("ali statusCode: %s, callId: %s, requestId: %s", *resp.StatusCode, *resp.Body.CallId, *resp.Body.RequestId)

	return nil
}
