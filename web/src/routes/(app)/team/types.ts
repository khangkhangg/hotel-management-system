// The schedule API's answers. Times are minutes from midnight, lengths in minutes.
export type Team = 'housekeeping' | 'front_desk';
export type Shift = { id: string; userId: string | null; day: string; start: number; end: number; team: Team };
export type Person = {
	userId: string;
	name: string;
	team: Team;
	kind: 'full' | 'part' | 'casual';
	label: string;
	maxWeekMinutes: number;
	freeDays: number[];
	weekMinutes: number;
	atLimit: boolean;
};
export type Window = { start: number; end: number; missing: number };
export type Cover = {
	needMinutes: number;
	haveMinutes: number;
	ifApprovedMinutes: number;
	extraMinutes: number;
	needByHour: number[];
	haveByHour: number[];
	ifApprovedByHour: number[];
	short: Window[];
	shortIfApproved: Window[];
	status: 'ok' | 'extra' | 'leave' | 'short';
};
export type Leave = {
	id: string;
	userId: string;
	name: string;
	firstDay: string;
	lastDay: string;
	note: string;
	state: 'asked' | 'approved' | 'declined';
	coverUserId: string | null;
	coverName: string;
};
export type Suggestion = { userId: string; name: string; kind: string; start: number; end: number; shiftId?: string };
export type Fix = {
	day: string;
	team: Team;
	kind: 'short' | 'leave' | 'extra';
	start: number;
	end: number;
	minutes: number;
	leaveId?: string;
	suggestion: Suggestion | null;
};
export type DayLoad = { arrivals: number; departures: number; cleanMinutes: number; occupancyPercent: number };
export type Week = {
	start: string;
	days: string[];
	budgetMinutes: number;
	plannedMinutes: number;
	nightOnCall: string;
	published: boolean;
	changed: boolean;
	people: Person[];
	shifts: Shift[];
	leave: Leave[];
	load: Record<string, DayLoad>;
	cover: Record<string, Record<Team, Cover>>;
	fixes: Fix[];
};
export type Candidate = { userId: string; name: string; team: Team; kind: string; freeThatDay: boolean; minutesLeft: number };
export type DayEffect = { day: string; team: Team; start: number; end: number; cover: Cover; withCover: Cover | null };
export type Effect = { leave: Leave; days: DayEffect[]; covers: Candidate[]; weekMinutes: number };
export type Swap = { id: string; day: string; start: number; end: number; fromName: string; toName: string; state: 'asked' | 'accepted' };
