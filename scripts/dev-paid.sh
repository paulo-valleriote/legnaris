#!/usr/bin/env bash
# Puts one account of the running `make dev` stack on the paid plan, which AI
# generation requires. It writes the comp subscription and the user's plan, without the
# plan.changed event, straight into the throwaway development container, so it
# cannot reach another database.
set -euo pipefail

# shellcheck source=scripts/dev-env.sh
. "$(dirname "$0")/dev-env.sh"
dev_env "$(cd "$(dirname "$0")/.." && pwd -P)"
readonly DATABASE="${DATABASE_NAME:-legnaris}"
email="${1:-}"

if [ -z "$email" ]; then
	echo "usage: make dev-paid EMAIL=you@example.com" >&2
	exit 2
fi

# The port the stack was started with, which MONGO_PORT may have changed.
port=$(docker port "$MONGO_CONTAINER" 2>/dev/null | sed -nE 's#^([0-9]+)/tcp.*#\1#p' | head -n1 || true)

# shellcheck disable=SC2016 # the script is JavaScript; nothing expands in the shell
docker exec -e "ACCOUNT_EMAIL=$email" "$MONGO_CONTAINER" mongosh --quiet \
	"mongodb://root:legnaris-dev-only@localhost:${port:-27017}/$DATABASE?replicaSet=rs0&retryWrites=true&authSource=admin&directConnection=true" --eval '
	const email = process.env.ACCOUNT_EMAIL.trim().toLowerCase();
	const user = db.users.findOne({ email });
	if (!user) {
		print(`no account for ${email}; sign up at the web client first`);
		quit(1);
	}
	const now = new Date();
	const stamp = now.getTime().toString(16).padStart(12, "0");
	const random = require("crypto").randomUUID();
	const id = `${stamp.slice(0, 8)}-${stamp.slice(8)}-7${random.slice(15)}`;
	if (!db.subscriptions.findOne({ user_id: user._id, status: { $in: ["active", "past_due"] } })) {
		db.subscriptions.deleteMany({ user_id: user._id, status: "pending" });
		db.subscriptions.insertOne({
			_id: id,
			user_id: user._id,
			plan_id: "paid",
			provider: "comp",
			status: "active",
			current_period_end: new Date(now.getTime() + 365 * 24 * 3600 * 1000),
			cancel_at_period_end: false,
			created_at: now,
			updated_at: now,
		});
	}
	db.users.updateOne({ _id: user._id, plan: { $ne: "paid" } }, { $set: { plan: "paid" }, $inc: { plan_version: NumberLong("1") } });
	print(`${email} is on the paid plan`);
'
