<?php
namespace Agreed\Itemcallbacks;
class S { static function esc(string $s): string { return $s; } static function two(string $s, int $k): bool { return true; } }
/** @param array<mixed> $e */
function a(array $m, array $e): void {
 array_map(S::esc(...), $m);
 array_map(S::esc(...), $e);
 array_map(fn (string $s) => $s, $m);
 array_map(fn (string $s) => $s, $e);
 array_map('strlen', $m);
 array_map('strlen', $e);
 array_filter($m, S::esc(...));
 array_filter($e, S::esc(...));
 array_filter($m, 'strlen');
 array_filter($m, fn (string $s) => $s === 'a');
 array_filter($m, S::two(...), ARRAY_FILTER_USE_BOTH);
 array_walk($m, S::two(...));
 array_walk($e, S::two(...));
 array_any($m, S::two(...));
 array_find($m, S::two(...));
 usort($m, S::two(...));
 array_map(S::two(...), $m, $e);
 array_map(S::two(...), $m, $m);
 array_reduce($m, S::two(...), 1);
}
