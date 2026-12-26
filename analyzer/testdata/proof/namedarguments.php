<?php

namespace NamedArguments;

function known(): string|false { return file_get_contents(length: 5, filename: 'a.txt'); }
function skipped(): string { return str_pad('a', 5, pad_type: STR_PAD_LEFT); }
function calendar(): int { return cal_days_in_month(year: 2026, calendar: CAL_GREGORIAN, month: 2); }
/** @return list<int> */
function steps(): array { return range(end: 5, start: 1); }
function wrongType(int $type): string { return str_pad('a', 5, pad_type: $type); }
function wrongMonth(int $month): int { return cal_days_in_month(year: 2026, calendar: CAL_GREGORIAN, month: $month); }
function wrongPath(string $path): string|false { return file_get_contents(length: 5, filename: $path); }
