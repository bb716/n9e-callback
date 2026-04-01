# n9e-callback

夜莺告警回调项目，支持企微、语音告警

### 企微
作用，绕过企微机器人20/s的限制，在一个企微群添加多个机器人，表示一个群的一组机器人
api接口，/api/v1/wecom?keys=aaa,bbb,xxxx
Query 参数，多个企微机器人逗号分割
```
keys=aaa,bbb,xxxx
```

Body体
```
{
    "msgtype": "markdown",
    "markdown": {
        "content": "事件内容"
    }
}
```

### 语音告警
作用，由于语音调用有限制，取腾讯和阿里两个渠道，先尝试腾讯，失败后尝试阿里
api接口，/api/v1/voice
Body体
```
{"TencentCalledNumber":"{{called_number}}","TencentTemplateId":"{{template_id}}","TencentTemplateParamSet":["","紧急","{{content}}"],"TencentVoiceSdkAppid":"{{appid}}","AliCalledNumber":"{{called_number}}","AliTtsCode": "{{code}}","AliTtsParam":{"severity":"紧急","info":"{{content}}"}}
```