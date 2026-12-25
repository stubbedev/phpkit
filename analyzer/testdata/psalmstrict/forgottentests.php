<?php

namespace ForgottenTests;

function f(mixed ...$x): bool { echo \count($x); return (bool) $x; }

function alone(mixed $m): void { if (isset($m['a'])) { f($m['a']); } }
function left(mixed $m, string $k): void { if (!isset($m[$k])) { return; } f($m[$k]); }
function both(mixed $m): void { if (isset($m['a'], $m['b'])) { f($m['b']); } }
function last(mixed $m, bool $x): void { if ($x && isset($m['a'])) { f($m['a']); } }
function disjoint(mixed $m, bool $x): void { if (!isset($m['a']) || $x) { return; } f($m['a']); }
function arms(mixed $m): void { f(isset($m['a']) ? $m['a'] : 1); }
function matched(mixed $m): void { f(match (true) { isset($m['a']) => $m['a'], default => 1 }); }
function looped(mixed $m, int $i): void { for (; isset($m[$i]); ++$i) { f($m[$i]); } }
function compared(mixed $m): void { if ('x' !== $m['a']) { f($m['a']); } }
function defaulted(mixed $m): void { if (!is_int($m['a'] ?? null)) { return; } f($m['a']); }
function anyKey(mixed $m, string $k): void { if (isset($m[$k]) && f($m['b'])) { f($m['b']); } }
function rewritten(mixed $m): void { if (!isset($m['a'])) { $m['a'] = 1; } f($m['a']); }
function besideFailed(mixed $m, string $k): void { if (null === $m) { $m = []; } if (!isset($m[$k])) { return; } f($m[$k]); }

function operand(mixed $m): void { if (isset($m['a']) && f($m['a'])) { f($m['a']); } }
function first(mixed $m, bool $x): void { if (isset($m['a']) && $x) { f($m['a']); } }
function item(mixed $m, bool $x): void { if (isset($m['a']) && $x) { f($m['b']); } }
function further(mixed $m): void { if (isset($m['a']) && isset($m['b'])) { f($m['b']); } }
function container(mixed $m): void { if (!$m || !isset($m['a'])) { return; } f($m['a']); }
function whereSet(mixed $m): void { if (isset($m['b']) && is_int($m['a'] ?? null)) { f($m['a']); } }
function conjoinedLoop(mixed $m, bool $x): void { while ($x && isset($m['a'])) { f($m['a']); } }
function written(mixed $m): void { $m['a'] = 1; if (isset($m['a'])) { f($m['a']); } }
function known(array $m): void { if (isset($m['a']['b'])) { f($m['a']['b']); } }
function beside(mixed $m, string $k): void { if (null === $m) { $m = []; } if (isset($m[$k])) { f($m[$k]); } }
function assigned(mixed $m): void { if ($v = $m['a']) { f($m['a'], $v); } }
