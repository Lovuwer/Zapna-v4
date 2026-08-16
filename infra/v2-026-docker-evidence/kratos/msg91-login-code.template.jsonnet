function(ctx)
  assert ctx.message_type == "sms" : "MSG91 courier accepts SMS only";
  assert ctx.template_type == "login_code_valid" : "MSG91 courier accepts login codes only";
  assert std.isString(ctx.recipient) && std.length(ctx.recipient) == 13 &&
    std.substr(ctx.recipient, 0, 3) == "+91" : "MSG91 courier requires an Indian E.164 recipient";
  assert std.isString(ctx.template_data.login_code) &&
    std.length(ctx.template_data.login_code) == 6 : "MSG91 courier requires a six-digit Ory code";
  {
    template_id: "__MSG91_TEMPLATE_ID__",
    mobile: std.substr(ctx.recipient, 1, 12),
    otp: ctx.template_data.login_code,
  }
