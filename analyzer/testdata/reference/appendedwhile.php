<?php
namespace AppendedWhile;
/** @return list<int> */
function appended(): array { $a = [1, 2]; foreach ($a as &$v) { if (count($a) < 5) { $a[] = 9; } } unset($v); return $a; }
function count1(): int { $a = [1, 2]; foreach ($a as &$v) { if (count($a) < 5) { $a[] = 9; } } unset($v); return count($a); }
function cond(): string { $a = [1, 2]; foreach ($a as &$v) { if (count($a) < 5) { $a[] = 9; } } unset($v); if (count($a) === 2) { return 'two'; } return 'more'; }
function last(): string { $a = [1, 2]; foreach ($a as &$v) { if (count($a) < 5) { $a[] = 'x'; } } unset($v); if ($a === [1, 2]) { return 'same'; } return 'other'; }
function seen(): string { $a = [1, 2]; $s = 'none'; foreach ($a as &$v) { if ($v === 9) { $s = 'nine'; } if (count($a) < 5) { $a[] = 9; } } unset($v); return $s; }
function typed(): string { $a = [1, 2]; foreach ($a as &$v) { if (is_string($v)) { return 'string'; } if (count($a) < 5) { $a[] = 'x'; } } unset($v); return 'ints'; }
function byValue(): string { $a = [1, 2]; foreach ($a as $v) { if ($v === 9) { return 'nine'; } $a[] = 9; } return 'copy'; }
function unsets(): int { $a = [1, 2, 3]; foreach ($a as $k => &$v) { unset($a[$k + 1]); } unset($v); return count($a); }
