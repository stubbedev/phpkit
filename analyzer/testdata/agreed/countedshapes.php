<?php
namespace Agreed\Countedshapes;
enum Dir { case A; case B; }
class L {
 /** @var array{int,int}|null */
 public ?array $lottery;
 /** @var array{int,int}|null */
 public $l2;
 /** @var array<int, array{0: \DateTime, 1: string|false, 2: float}> */
 public $pool;
 /** @var array<int, array{0: int, 1: string|false}|list<int>> */
 public $pool2;
 function a(): void {
  if (count($this->lottery ?? []) === 2) { \Agreed\shown($this->lottery); }
  if (count($this->lottery ?? []) === 2 && random_int(1, $this->lottery[1]) <= $this->lottery[0]) { \Agreed\shown($this->lottery); }
  if (count($this->l2 ?? []) === 2) { \Agreed\shown($this->l2); }
  if (count($this->l2 ?? []) !== 2) { \Agreed\shown($this->l2); }
  if (count($this->l2 ?? []) > 0) { \Agreed\shown($this->l2); }
  if (count($this->l2 ?? []) !== 0) { \Agreed\shown($this->l2); }
 }
 /** @param array<string,mixed> $m
  * @param list<int>|null $li */
 function b(int $p, array $u, string $id, array $m, ?array $li, ?array $n): mixed {
  if (count($this->pool[$p] ?? []) !== 3) { \Agreed\shown($this->pool[$p]); }
  if (count($this->pool[$p] ?? []) === 3) { \Agreed\shown($this->pool[$p]); }
  \Agreed\shown($this->pool[$p]);
  if (count($li ?? []) === 0) { \Agreed\shown($li); } else { \Agreed\shown($li); }
  if (count($n ?? []) === 2) { \Agreed\shown($n); } else { \Agreed\shown($n); }
  if (count($n ?? []) !== 2) { \Agreed\shown($n); } else { \Agreed\shown($n); }
  if (count($u[$id] ?? []) === 1) { \Agreed\shown($u[$id]); } else { \Agreed\shown($u[$id]); }
 }
 /** @param Dir|'asc'|'desc' $d
  * @param 'asc'|'desc' $e */
 function c($d, $e, string $f): void {
  if (strtolower($e) === 'asc') { } elseif (strtolower($e) === 'desc') { }
  if (strtolower($f) === 'asc') { } elseif (strtolower($f) === 'desc') { \Agreed\shown(strtolower($f)); }
 }
}
