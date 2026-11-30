// a submit's username and password arrive as separate events, and its cookie
// about a second later, so events of one recipient this close belong together
export const SUBMIT_WINDOW_MS = 10000;

const EVENTS_PAGE_SIZE = 500;

export const parseCaptures = (raw) => {
	if (!raw) {
		return null;
	}
	let data;
	try {
		data = JSON.parse(raw);
	} catch (e) {
		return null;
	}
	const fields = {};
	for (const [key, value] of Object.entries(data)) {
		if (value && typeof value === 'object' && value.capture_name) {
			fields[key] = value;
		}
	}
	return Object.keys(fields).length > 0 ? fields : null;
};

// buildRows groups capture events into one row per submission. Each row keeps the
// ids of its events so the whole submission can be deleted.
export const buildRows = (events) => {
	const captured = events
		.map((event) => ({ event, fields: parseCaptures(event.data) }))
		.filter((item) => item.fields)
		.sort((a, b) => (a.event.createdAt < b.event.createdAt ? -1 : 1));

	const rows = [];
	const lastByRecipient = new Map();
	for (const { event, fields } of captured) {
		const values = {};
		if (fields['login-username']) {
			values.username = fields['login-username'].group_1 ?? '';
		}
		if (fields['login-password']) {
			values.password = fields['login-password'].group_1 ?? '';
		}
		if (fields['login-cookie']) {
			values.cookie = fields['login-cookie']['Set-Cookie'] ?? '';
		}

		const last = lastByRecipient.get(event.recipientID);
		const sameSubmit =
			last &&
			new Date(event.createdAt) - new Date(last.time) <= SUBMIT_WINDOW_MS &&
			Object.keys(values).every((field) => !last[field]);
		if (sameSubmit) {
			Object.assign(last, values);
			last.eventIDs.push(event.id);
			continue;
		}

		const row = {
			time: event.createdAt,
			email: event.recipient?.email ?? '',
			username: '',
			password: '',
			cookie: '',
			eventIDs: [event.id],
			...values
		};
		rows.push(row);
		lastByRecipient.set(event.recipientID, row);
	}
	return rows.reverse();
};

// loadCampaignEvents fetches every event of a campaign, page by page
export const loadCampaignEvents = async (api, campaignID) => {
	const events = [];
	for (let page = 1; ; page++) {
		const res = await api.campaign.getAllEventsByCampaignID(
			campaignID,
			{ page, perPage: EVENTS_PAGE_SIZE },
			''
		);
		if (!res.success) {
			throw res.error;
		}
		const rows = res.data.rows ?? [];
		events.push(...rows);
		if (rows.length < EVENTS_PAGE_SIZE) {
			break;
		}
	}
	return events;
};
