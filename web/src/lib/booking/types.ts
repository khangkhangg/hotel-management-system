export type Room = { id: string; number: string; floor: number; status: string; roomTypeId: string; roomTypeName: string };
export type Stay = {
	id: string;
	reservationId: string;
	code: string;
	status: 'pending' | 'confirmed' | 'checked_in' | 'checked_out' | 'cancelled' | 'no_show';
	guestName: string;
	roomId: string | null;
	roomTypeId: string;
	roomTypeName: string;
	from: string;
	to: string;
	adults: number;
	children: number;
	total: number;
	currency: string;
	source: string;
	/** What is still owed. Only on stays the desk settles today: arrivals and guests in the house. */
	balance?: number; fullBalance?: number; leftEarlier?: boolean; leftToday?: boolean;
	/** A foreign guest on a live stay with no stay registration yet. */
	needsRegistration?: boolean;
};
export type Block = { id: string; roomId: string; from: string; to: string; reason: string };
export type Hold = { id: string; name: string; from: string; to: string; rooms: number; unlinked: number; releaseOn: string };
export type StopSell = { roomTypeId: string; from: string; to: string };
export type CalendarData = { rooms: Room[]; stays: Stay[]; blocks?: Block[]; holds?: Hold[]; stopSells?: StopSell[]; checkoutCutoff?: string };
export type RoomType = { id: string; name: string; baseGuests: number; maxGuests: number; rooms: number; beds?: string; sizeM2?: number; amenities?: string[] };
export type RatePlan = { id: string; roomTypeId: string; name: string; lateCancelPenalty: string; mealPlan: string; monthlyRent?: number; minNights?: number; maxNights?: number; freeCancelDays?: number; lateCancelCost?: string; freeCancelUntilDays?: number | null; lowestPrice?: number | null };

export type Night = { date: string; price: number };
export type ReservationRoom = {
	id: string;
	roomTypeId: string;
	roomTypeName: string;
	roomId: string | null;
	roomNumber: string | null;
	ratePlanId: string;
	from: string;
	to: string;
	adults: number;
	children: number;
	nights: Night[];
};
export type Guest = { id: string; name: string; email?: string; phone?: string; country?: string; notes?: string; stays?: number; registrations?: number; lastStay?: string; total?: number; careNeeds?: string; marketingConsent?: boolean; registration?: 'none' | 'received' | 'verified'; keptUntil?: string };
export type Reservation = {
	id: string;
	code: string;
	status: Stay['status'];
	total: number;
	currency: string;
	source: string;
	policyVersion?: string;
	createdAt: string;
	guest: Guest;
	rooms: ReservationRoom[];
};
export type FolioLine = { id: string; kind: string; description: string; quantity: number; unitPrice: number; amount: number; periodId?: string };
export type Refund = { id: string; amount: number; reason: string; decidedReason?: string; status: 'pending' | 'done' | 'rejected' | 'withdrawn' };
export type Payment = { id: string; method: string; amount: number; note: string; status: string; createdAt: string; refunds: Refund[] };
export type BillingPeriod = { id: string; seq: number; from: string; to: string; dueOn: string; status: 'upcoming' | 'draft' | 'open' | 'issued'; rent?: number; total: number; owed: number; lateFee?: number; waiverId?: string | null; waiverMine?: boolean };
export type Deposit = { due: number; held: number; waiting: number; applied: number; returned: number; back?: number; uses?: string[] };
export type Folio = { longStay?: { otherTotal: number; otherOwed: number; dueNow: number; periods: BillingPeriod[]; canWaive?: boolean; agreementNeeded: boolean; agreementOn: string | null; deposit: Deposit };folioId: string; currency: string; lines: FolioLine[]; payments: Payment[]; total: number; paid: number; refunded: number; balance: number };
export type ThreadItem = {
	type: 'note' | 'event';
	id?: string;
	at: string;
	author: string;
	authorRole?: string;
	body?: string;
	removed?: boolean;
	removedBy?: string;
	pinned?: boolean;
	edited?: boolean;
	mine?: boolean;
	mentions?: { name: string; role: string; done: boolean }[];
	action?: string;
	label?: string;
	undoable?: boolean;
};
export type Thread = { pinned: ThreadItem[]; items: ThreadItem[] };
export type Colleague = { id: string; name: string; role: string };
export type Alert = {
	id: string;
	checkKind: string;
	severity: 'urgent' | 'warning' | 'info';
	reason: { text: string; facts?: Record<string, unknown> };
	action: { kind: string; label: string; changes?: string[]; params?: Record<string, unknown> } | null;
	targetRole: string;
};

export type Quote = { nights: number; total: number; currency: string; available: boolean };
/** One room of a new booking. The guests and dates are shared by the whole booking. */
export type BookingLine = { /** Empty means the room follows the booking's dates. */ from: string; to: string; roomType: string; ratePlan: string; offerId?: string; adults: string; children: string; quote: Quote | null; error: string };
