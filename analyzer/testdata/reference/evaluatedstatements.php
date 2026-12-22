<?php
namespace Evaluatedstatements;
function s(): string { return 'a'; }
/** @return list<int> */ function ar(): array { return []; }
class P { public string $p = ''; public ?P $q = null; function m(): string { return ''; } static function st(): string { return ''; } static function sa(): array { return []; } }
class Q extends P {
function a(string $v, P $o, \Closure $c, mixed $mx): void {
  if (!is_null($a = s())) { echo 1; }
  if (!is_null($b = static::st())) { echo 1; }
  if (!is_null($c1 = static::sa())) { echo 1; }
  if (!is_array($d = static::sa())) { echo 1; }
  if (!is_string($e = $o->m())) { echo 1; }
  if (is_null($f = s())) { echo 1; }
  if (is_null($g = $v)) { echo 1; }
  if (!is_string($v = trim($v))) { echo 1; }
  if ($c instanceof \Closure && !is_string($v = strtolower($v))) { echo 1; }
  $h = 'x';
  if (!is_string($h = $h . 'a')) { echo 1; }
  if (!is_int($i = 5)) { echo 1; }
  if (!is_int($i = $i + 1)) { echo 1; }
  if (!is_string($o->p = s())) { echo 1; }
  if (is_null($o->p = s())) { echo 1; }
  if (is_object($j = $o)) { echo 1; }
  if (is_int($k = s())) { echo 1; }
  if (is_numeric($l = 5)) { echo 1; }
  if (is_callable($m = 'strlen')) { echo 1; }
  if ($n = s() and is_string($n)) { echo 1; }
  if (is_string($mx = s())) { echo 1; }
  if (is_scalar($q = s())) { echo 1; }
  if (is_null($r = null)) { echo 1; }
}
}
