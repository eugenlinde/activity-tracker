import plistlib
import sys
import uuid

OBJECT = "￼"
DAYS_BACK = 90


def new_id():
    return str(uuid.uuid4()).upper()


def output(action_id, name):
    return {"Type": "ActionOutput", "OutputUUID": action_id, "OutputName": name}


def text(template, attachments=()):
    ranges = {}
    position = 0
    for attachment in attachments:
        position = template.index(OBJECT, position)
        ranges["{%d, 1}" % position] = attachment
        position += 1
    value = {"string": template, "attachmentsByRange": ranges}
    return {"Value": value, "WFSerializationType": "WFTextTokenString"}


def attachment(value):
    return {"Value": value, "WFSerializationType": "WFTextTokenAttachment"}


def action(identifier, parameters):
    return {
        "WFWorkflowActionIdentifier": "is.workflow.actions." + identifier,
        "WFWorkflowActionParameters": parameters,
    }


def repeat_item(*aggrandizements):
    return {
        "Type": "Variable",
        "VariableName": "Repeat Item",
        "Aggrandizements": list(aggrandizements),
    }


def sample_property(name):
    return {"Type": "WFPropertyVariableAggrandizement", "PropertyName": name}


ISO_DATE = {
    "Type": "WFDateFormatVariableAggrandizement",
    "WFDateFormatStyle": "ISO 8601",
    "WFISO8601IncludeTime": True,
}


def health_samples(action_id, sample_type):
    template = {
        "Property": "Type",
        "Operator": 4,
        "Removable": False,
        "Bounded": True,
        "Values": {
            "Enumeration": {
                "Value": sample_type,
                "WFSerializationType": "WFStringSubstitutableState",
            },
        },
    }
    recent = {
        "Property": "Start Date",
        "Operator": 1001,
        "Removable": False,
        "Bounded": True,
        "Values": {"Number": str(DAYS_BACK), "Unit": 16},
    }
    content_filter = {
        "Value": {
            "WFActionParameterFilterPrefix": 1,
            "WFContentPredicateBoundedDate": False,
            "WFActionParameterFilterTemplates": [template, recent],
        },
        "WFSerializationType": "WFContentPredicateTableTemplate",
    }
    return action("filter.health.quantity", {
        "UUID": action_id,
        "WFContentItemFilter": content_filter,
        "WFContentItemSortProperty": "Start Date",
        "WFContentItemSortOrder": "Latest First",
        "WFContentItemLimitEnabled": True,
        "WFContentItemLimitNumber": 30,
    })


def samples_as_json(sample_type):
    samples_id, group_id, entry_id, end_id, joined_id = (new_id() for _ in range(5))
    date = repeat_item(sample_property("Start Date"), ISO_DATE)
    value = repeat_item(sample_property("Value"))
    entry = text('{"date":"%s","value":"%s"}' % (OBJECT, OBJECT), [date, value])
    actions = [
        health_samples(samples_id, sample_type),
        action("repeat.each", {
            "GroupingIdentifier": group_id,
            "WFControlFlowMode": 0,
            "WFInput": attachment(output(samples_id, "Health Samples")),
        }),
        action("gettext", {"UUID": entry_id, "WFTextActionText": entry}),
        action("repeat.each", {
            "GroupingIdentifier": group_id,
            "WFControlFlowMode": 2,
            "UUID": end_id,
        }),
        action("text.combine", {
            "UUID": joined_id,
            "WFTextSeparator": "Custom",
            "WFTextCustomSeparator": ",",
            "text": attachment(output(end_id, "Repeat Results")),
        }),
    ]
    return actions, output(joined_id, "Combined Text")


def build(address):
    token_id, body_id, answer_id = (new_id() for _ in range(3))
    token = output(token_id, "Token")
    weight_actions, weights = samples_as_json("Weight")
    body_fat_actions, body_fat = samples_as_json("Body Fat Percentage")
    body = text('{"weights":[%s],"bodyFat":[%s]}' % (OBJECT, OBJECT), [weights, body_fat])
    headers = {
        "Value": {
            "WFDictionaryFieldValueItems": [{
                "WFItemType": 0,
                "WFKey": text("Authorization"),
                "WFValue": text("Bearer " + OBJECT, [token]),
            }],
        },
        "WFSerializationType": "WFDictionaryFieldValue",
    }
    actions = [
        action("gettext", {
            "UUID": token_id,
            "CustomOutputName": "Token",
            "WFTextActionText": "",
        }),
        *weight_actions,
        *body_fat_actions,
        action("gettext", {
            "UUID": body_id,
            "CustomOutputName": "Body",
            "WFTextActionText": body,
        }),
        action("downloadurl", {
            "UUID": answer_id,
            "WFURL": address + "/api/apple-health/sync",
            "WFHTTPMethod": "POST",
            "ShowHeaders": True,
            "WFHTTPHeaders": headers,
            "WFHTTPBodyType": "File",
            "WFRequestVariable": attachment(output(body_id, "Body")),
        }),
        action("showresult", {
            "Text": text("Answer: " + OBJECT, [output(answer_id, "Contents of URL")]),
        }),
        action("openurl", {
            "WFInput": address + "/apple-health",
        }),
    ]
    questions = [
        {
            "ActionIndex": 0,
            "Category": "Parameter",
            "ParameterKey": "WFTextActionText",
            "Text": "Sync token from the Apple Health page",
            "DefaultValue": "",
        },
    ]
    workflow = {
        "WFWorkflowMinimumClientVersion": 900,
        "WFWorkflowMinimumClientVersionString": "900",
        "WFWorkflowClientVersion": "2607.0.5",
        "WFWorkflowIcon": {
            "WFWorkflowIconStartColor": 4282601983,
            "WFWorkflowIconGlyphNumber": 59511,
        },
        "WFWorkflowTypes": [],
        "WFWorkflowInputContentItemClasses": [],
        "WFWorkflowOutputContentItemClasses": [],
        "WFWorkflowHasShortcutInputVariables": False,
        "WFWorkflowHasOutputFallback": False,
        "WFWorkflowImportQuestions": questions,
        "WFWorkflowActions": actions,
    }
    return workflow


if __name__ == "__main__":
    with open(sys.argv[1], "wb") as target:
        plistlib.dump(build(sys.argv[2]), target, fmt=plistlib.FMT_BINARY)
