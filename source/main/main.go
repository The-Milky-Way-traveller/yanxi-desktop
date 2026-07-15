package main

import (
    "encoding/json"
    "fmt"
    "os"
from source.modules.agent.agent import handler as handler_agent
from source.modules.api.api import handler as handler_api
from source.modules.config.config import handler as handler_config
from source.modules.db.db import handler as handler_db
from source.modules.diff.diff import handler as handler_diff
from source.modules.history.history import handler as handler_history
from source.modules.mcpclient.mcpclient import handler as handler_mcpclient
from source.modules.message.message import handler as handler_message
from source.modules.models.models import handler as handler_models
from source.modules.permission.permission import handler as handler_permission
from source.modules.provider.provider import handler as handler_provider
from source.modules.pubsub.pubsub import handler as handler_pubsub
from source.modules.session.session import handler as handler_session
from source.modules.tools.tools import handler as handler_tools

)
func run(request map[string]interface{}) map[string]interface{} {
    module, _ := request["module"].(string)
    # agent depends on: llm, tools, permission, history, mcpclient
    if module == "agent":
        # TODO: chain llm → tools → permission → history → mcpclient → agent
        return handler_agent(request)
    # api depends on: agent, session, message, config, mcpclient, db
    if module == "api":
        # TODO: chain agent → session → message → config → mcpclient → db → api
        return handler_api(request)
    if module == "config":
        return handler_config(request)
    if module == "db":
        return handler_db(request)
    if module == "diff":
        return handler_diff(request)
    # history depends on: db
    if module == "history":
        # TODO: chain db → history
        return handler_history(request)
    # mcpclient depends on: config
    if module == "mcpclient":
        # TODO: chain config → mcpclient
        return handler_mcpclient(request)
    # message depends on: db
    if module == "message":
        # TODO: chain db → message
        return handler_message(request)
    if module == "models":
        return handler_models(request)
    if module == "permission":
        return handler_permission(request)
    # provider depends on: models
    if module == "provider":
        # TODO: chain models → provider
        return handler_provider(request)
    if module == "pubsub":
        return handler_pubsub(request)
    # session depends on: db
    if module == "session":
        # TODO: chain db → session
        return handler_session(request)
    # tools depends on: config, permission
    if module == "tools":
        # TODO: chain config → permission → tools
        return handler_tools(request)

    return map[string]interface{}{"result": nil, "error": map[string]interface{}{"code": "GATEWAY_ROUTE_NOT_FOUND", "message": fmt.Sprintf("Unknown module: %s", module), "retryable": false, "source_module": "main"}}
}
func main() {
    if len(os.Args) < 2 {
        data, _ := json.MarshalIndent(map[string]interface{}{"result": nil, "error": map[string]interface{}{"code": "GATEWAY_ROUTE_NOT_FOUND", "message": "Usage: main <module>"}}, "", "  ")
        fmt.Println(string(data))
        os.Exit(1)
    }
    result := run(map[string]interface{}{"module": os.Args[1]})
    data, _ := json.MarshalIndent(result, "", "  ")
    fmt.Println(string(data))
}
