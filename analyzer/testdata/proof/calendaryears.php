<?php
namespace CalendarYears;
function any(int $year): int { return cal_days_in_month(CAL_GREGORIAN, 2, $year); }
function late(): int { return cal_days_in_month(CAL_FRENCH, 2, 15); }
function zero(): int { return cal_days_in_month(CAL_JULIAN, 2, 0); }
function leap(): int { return cal_days_in_month(CAL_GREGORIAN, 2, 2024) + cal_days_in_month(CAL_FRENCH, 12, 14); }
