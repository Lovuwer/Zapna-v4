export class HumanInputRequired extends Error {
  constructor(message = "Masked human OTP input is required.") {
    super(message);
    this.name = "HumanInputRequired";
    this.code = "phase1.golden.human_input_required";
    this.safeMessage = message;
  }
}

export function requireMaskedOTPInput(input = process.stdin, output = process.stdout) {
  if (!input.isTTY || !output.isTTY) throw new HumanInputRequired();
}

export async function readMaskedOTP(prompt = "OTP: ") {
  requireMaskedOTPInput();
  process.stdout.write(prompt);
  process.stdin.setRawMode(true);
  process.stdin.resume();
  process.stdin.setEncoding("utf8");
  let value = "";
  try {
    return await new Promise((resolve, reject) => {
      const onData = (key) => {
        if (key === "\u0003") {
          cleanup();
          reject(new Error("OTP input cancelled"));
          return;
        }
        if (key === "\r" || key === "\n") {
          cleanup();
          process.stdout.write("\n");
          if (!/^\d{6}$/.test(value)) reject(new Error("OTP must contain exactly six digits"));
          else resolve(value);
          return;
        }
        if (key === "\u007f" || key === "\b") {
          value = value.slice(0, -1);
          return;
        }
        if (/^\d$/.test(key) && value.length < 6) value += key;
      };
      const cleanup = () => process.stdin.off("data", onData);
      process.stdin.on("data", onData);
    });
  } finally {
    process.stdin.setRawMode(false);
    process.stdin.pause();
  }
}
