<?php
namespace Mappedarrays;
use function PHPStan\dumpType;
/** @param array<mixed> $am
 * @param list<int> $l
 * @param list<string> $s
 * @param array<string, list<int>> $ls */
function c(array $am, array $l, array $s, array $ls, array $raw): void {
  var_dump(array_map(fn ($a7, $a8) => [$a7, $a8], $am, $am));
  var_dump(array_map(fn (int $a7, int $a8) => $a7 + $a8, $l, $l));
  var_dump(array_map(fn (int $a7, int $a8) => $a7 + $a8, $l, $s));
  var_dump(array_map(fn (int $a7, string $a8) => 1, $l, $s));
  var_dump(array_map(fn (int $a7, string $a8, int $o = 1) => 1, $l, $s));
  var_dump(array_map(fn ($a7, $a8, $a9) => 1, $l, $l));
  var_dump(array_map(fn (int $a7, int $a8) => 1, ...$ls));
  var_dump(array_map(fn (int $a7, int $a8) => 1, $l, ...$ls));
  var_dump(array_map(fn (int $a7, int $a8) => 1, [1], [1, 2]));
  var_dump(array_map(fn (int $a7, int $a8) => 1, [1, 3], [1, 2]));
  var_dump(array_map(fn (int $a7, int ...$a8) => 1, $l, $s));
  var_dump(array_map(null, $l, $s));
  var_dump(array_map(strcmp(...), $s, $l));
  var_dump(array_map('strcmp', $s, $s));
  var_dump(array_map('strcmp', $s));
  var_dump(array_map(fn (int $a7, int $a8) => 1, $am, $raw));
}
