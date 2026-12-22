<?php
namespace Agreed\Countedmixed;
class L {
 /** @param array<string,mixed> $m
  * @param array{int,int}|null $s
  * @param array{int,int}|array{int} $s2
  * @param array{0:int,1?:int}|null $s3
  * @param array{int}|list<string>|null $s4 */
 function b(array $u, string $id, array $m, mixed $x, $y, $s, $s2, $s3, $s4): void {
  if (count($x) === 1) { \Agreed\shown($x); } else { \Agreed\shown($x); }
  if (count($y ?? []) === 1) { \Agreed\shown($y); } else { \Agreed\shown($y); }
  if (count($y ?? [])) { \Agreed\shown($y); } else { \Agreed\shown($y); }
  if (count($s ?? []) === 1) { \Agreed\shown($s); } else { \Agreed\shown($s); }
  if (count($s ?? []) >= 2) { \Agreed\shown($s); } else { \Agreed\shown($s); }
  if (count($s ?? []) > 1) { \Agreed\shown($s); } else { \Agreed\shown($s); }
  if (count($s3) === 2) { \Agreed\shown($s3); } else { \Agreed\shown($s3); }
 }
 /** @param 'a'|'b' $e */
 function c($e, string $f): void {
  if (trim($f) === 'a') { \Agreed\shown(trim($f)); } else { \Agreed\shown(trim($f)); }
  if (trim($f) === '') { \Agreed\shown(trim($f)); } else { \Agreed\shown(trim($f)); }
  if (trim($f) !== 'a') { \Agreed\shown(trim($f)); } else { \Agreed\shown(trim($f)); }
  if ('a' === substr($f, 1)) { \Agreed\shown(substr($f, 1)); } else { \Agreed\shown(substr($f, 1)); }
  if ('a' === dirname($f)) { \Agreed\shown(dirname($f)); } else { \Agreed\shown(dirname($f)); }
  if (1 === strlen($e)) { \Agreed\shown(strlen($e)); }
  if (3 === strlen($f)) { \Agreed\shown(strlen($f)); }
  if (strrev($f) === $e) { \Agreed\shown(strrev($f)); }
  if (trim($f) === $e) { \Agreed\shown(trim($f)); }
 }
}
