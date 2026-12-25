<?php
namespace Proof\Splittexts;
function contained(string $s): string { if (!str_contains($s, ',')) { return ''; } [$a, $b] = explode(',', $s); return $a . $b; }
function limited(string $s): string { if (!str_contains($s, ',')) { return ''; } [$a, $b] = explode(',', $s, 2); return $a . $b; }
function third(string $s): string { if (!str_contains($s, ',')) { return ''; } [$a, $b, $c] = explode(',', $s, 2); return $a . $b . $c; }
function positioned(string $s): string { if (strpos($s, ',') === false) { return ''; } [, $b] = explode(',', $s); return $b; }
function named(string $s, string $by): string { if ($by === '' || !str_contains($s, $by)) { return ''; } return explode($by, $s)[1]; }
function unchecked(string $s): string { [$a, $b] = explode(',', $s); return $a . $b; }
function other(string $s): string { if (!str_contains($s, ';')) { return ''; } [$a, $b] = explode(',', $s); return $a . $b; }
function written(string $s, string $t): string { if (!str_contains($s, ',')) { return ''; } $s = $t; [$a, $b] = explode(',', $s); return $a . $b; }
function whole(string $s): string { if (!str_contains($s, ',')) { return ''; } [$a, $b] = explode(',', $s, 1); return $a . $b; }
function dropped(string $s): string { if (!str_contains($s, ',')) { return ''; } [$a, $b] = explode(',', $s, -1); return $a . $b; }
function insensitive(string $s): string { if (stripos($s, 'x') === false) { return ''; } [$a, $b] = explode('x', $s); return $a . $b; }
function begun(string $s): string { if (!str_starts_with($s, '/')) { return ''; } [, $b] = explode(string: $s, separator: '/'); return $b; }
function qualified(string $s): string { if (!\str_contains($s, ',')) { return ''; } [$a, $b] = \explode(',', $s); return $a . $b; }
function remembered(string $s): string { $at = strpos($s, ','); if ($at === false) { return ''; } [$a, $b] = explode(',', $s); return $a . $b; }
function rewritten(string $s, string $t): string { $has = str_contains($s, ','); $s = $t; if (!$has) { return ''; } [$a, $b] = explode(',', $s); return $a . $b; }
