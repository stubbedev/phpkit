<?php
namespace Agreed\Emptycorrelations;
function keys(): array { return ['a']; }
function get(int $i, string $k): mixed { return $i; }
function up(mixed $a): int|\Exception { return $a ? 1 : new \Exception; }
function f1(array $meta, bool $d): void {
  if (!empty($meta)) { $rk = keys(); }
  if ($d) { echo 1; }
  if (!empty($meta)) { foreach ($rk as $k) { echo $k; } } }
function f2(array $meta): void { $d = false;
  if (!empty($meta)) { $rk = keys(); foreach ($rk as $k) { $n = $meta[$k] ?? ''; if ($n !== get(1, $k)) { $d = true; break; } } }
  if (!empty($meta)) { foreach ($rk as $k) { echo $k; } } }
function f3(array $meta, ?\ArrayObject $old): void { $d = false;
  if (!empty($meta)) { $rk = keys(); foreach ($rk as $k) { if (rand()) { $d = true; break; } } }
  if (!$d && $old) { return; }
  if (!empty($meta)) { foreach ($rk as $k) { echo $k; } } }
function f4(array $meta, ?\ArrayObject $old): void { $d = false;
  if (!empty($meta)) { $rk = keys(); foreach ($rk as $k) { if (rand()) { $d = true; break; } } }
  if ($old) { $id = up(1); } else { $id = up(0); }
  if ($id instanceof \Exception || 0 === $id) { return; }
  if (!empty($meta)) { foreach ($rk as $k) { echo $k; } } }
function f5(array $meta, array $x): void { $d = false;
  foreach ($x as $f) { if (get(1, $f)) { $d = true; break; } }
  if (!empty($meta)) { $rk = keys(); foreach ($rk as $k) { if (rand()) { $d = true; break; } } }
  if (!empty($meta)) { foreach ($rk as $k) { echo $k; } } }
function f6(array $meta, array $x, ?\ArrayObject $old): void { $d = false;
  foreach ($x as $f) { if (get(1, $f)) { $d = true; break; } }
  if (!empty($meta)) { $rk = keys(); foreach ($rk as $k) { if (rand()) { $d = true; break; } } }
  if (!$d && $old) { return; }
  if ($old) { $id = up(1); } else { $id = up(0); }
  if ($id instanceof \Exception || 0 === $id) { return; }
  if (!empty($meta)) { foreach ($rk as $k) { echo $k; } } }
function g1(array $meta): void { if ($meta) { $rk = 1; } echo 1; if ($meta) { echo $rk; } }
function g2(array $meta): void { if ($meta !== []) { $rk = 1; } echo 1; if ($meta !== []) { echo $rk; } }
function g3(string $meta): void { if (!empty($meta)) { $rk = 1; } echo 1; if (!empty($meta)) { echo $rk; } }
function g4(array $meta): void { if (!empty($meta)) { $rk = 1; } echo 1; if (!empty($meta)) { echo $rk; } }
function g5(array $meta): void { if (empty($meta)) { echo 1; } else { $rk = 1; } echo 1; if (empty($meta)) { return; } echo $rk; }
function g6(array $meta): void { if (count($meta) > 0) { $rk = 1; } echo 1; if (count($meta) > 0) { echo $rk; } }
function g7(mixed $meta): void { if (!empty($meta)) { $rk = 1; } echo 1; if (!empty($meta)) { echo $rk; } }
/** @param array<string, int> $meta */ function g8(array $meta): void { if (!empty($meta)) { $rk = 1; } echo 1; if (!empty($meta)) { echo $rk; } }
