<?php

namespace Rules\ConstructedValues;

/** @param 'P1X'|'P1D' $either */
function constructed(string $text, string $either): void {
  new \DateTime('2020-13-45');
  new \DateTimeImmutable('2020-01-32 10:00');
  new \DateTime('2020-01-02 25:00');
  new \DateTime('2020-01-02T10:60');
  new \DateTime('2020-02-31');
  new \DateTime('2020-12-31 24:59');
  new \DateTime('');
  new \DateTime($text);
  new \DateInterval('x');
  new \DateInterval('');
  new \DateInterval('P');
  new \DateInterval('P1D1Y');
  new \DateInterval('P1DT');
  new \DateInterval('1 day');
  new \DateInterval($either);
  new \DateInterval('P1Y2M3W4DT5H6M7S');
  new \DateInterval('P123456789012D');
  new \DateInterval('P0001-00-04T05:06:07');
  new \DateInterval('P1D ');
  new \DateInterval('P1DR5');
  new \DateInterval($text);
}

function classNames(string $s, ?string $n, string|object $m): void {
  echo $s::class;
  echo ('a' . $s)::class;
  echo $n::class;
  echo $m::class;
}

function filters(string $s, int $flags): void {
  var_dump(filter_var($s, FILTER_VALIDATE_INT, FILTER_NULL_ON_FAILURE | FILTER_THROW_ON_FAILURE));
  var_dump(filter_var($s, FILTER_VALIDATE_INT, ['flags' => FILTER_NULL_ON_FAILURE | FILTER_THROW_ON_FAILURE]));
  var_dump(filter_var($s, FILTER_VALIDATE_INT, FILTER_THROW_ON_FAILURE));
  var_dump(filter_var($s, FILTER_VALIDATE_INT, $flags));
}

/** @return array<int> */
function &replaced(): array {
  $x = [1];
  try { return $x; } finally { $x = 1; }
}
/** @return array<int> */
function &extended(): array {
  $x = [1];
  try { return $x; } finally { $x[] = 1; }
}
/** @return array<int> */
function copied(): array {
  $x = [1];
  try { return $x; } finally { $x = 1; }
}

/** @return \Generator<int, int, string, void> */
function strings(): \Generator { $x = yield 1; echo $x; }
/** @return \Generator<int, int, int, void> */
function integers(): \Generator { yield from strings(); }
/** @return \Generator<int, int, mixed, void> */
function anything(): \Generator { yield from strings(); }
/** @return \Generator<int, int, string|int, void> */
function either(): \Generator { yield from strings(); }
/** @return \Generator<int, int, string, void> */
function same(): \Generator { yield from strings(); }
/** @return iterable<int, int> */
function plain() { yield from strings(); }
