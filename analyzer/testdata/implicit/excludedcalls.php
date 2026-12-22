<?php
namespace Excludedcalls;
/** @return never */
function nev() { exit; }
/**
 * @template T
 * @param T $a
 * @return T
 */
function id($a) { return $a; }
/** @param int $d */
function a(string $s, int $i, $d): void {
  if (false) { return; echo 1; }
  if (is_int($s)) { return; echo 1; }
  if (is_int($s)) { nev(); echo 1; }
  if (is_int($s)) { id($s); echo 1; }
  if (is_int($s)) { throw new \Exception; echo 1; }
  if (is_int($s)) { while (true) {} echo 1; }
  if (is_int($s)) { id(nev()); echo 1; }
  if (!is_int($d)) { id($d); echo 1; }
  if (is_int($s)) { $q = id($s); echo 1; }
  if (is_int($s)) { exit; echo 1; }
  foreach ([] as $z) { id($z); echo 1; }
}
function b(string $s): void { if (is_int($s)) { id($s); } echo 1; }
