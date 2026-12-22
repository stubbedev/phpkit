<?php
namespace DiscardedResults;
class L { /** @return false */ function no(): bool { return false; } /** @return true */ function yes(): bool { return true; } function vd(): void { echo 1; }
 function a(mixed $m, int $i, L $l): void {
  echo match (true) { $this->no() => 1, default => 2 };
  echo match (true) { $this->yes() => 1, default => 2 };
  echo match (true) { $i > 1 => 1, $this->no() => 3, default => 2 };
  echo match (false) { $this->yes() => 1, default => 2 };
  echo match (false) { $this->no() => 1, default => 2 };
  echo match (true) { $l instanceof L => 1, default => 2 };
  echo match (true) { $l instanceof \Exception => 1, default => 2 };
  echo match (true) { is_int($i) => 1, default => 2 };
  echo match (true) { is_string($i) => 1, default => 2 };
  echo match (true) { !$this->no() => 1, default => 2 };
  echo match (true) { $this->no() && $i > 1 => 1, default => 2 };
  echo match (true) { $i > 1 => 1, $this->yes() => 3 };
  echo match (true) { $i === 'a' => 1, default => 3 };
  if ($this->vd()) { echo 1; }
  if (!$this->vd()) { echo 1; }
  echo $this->vd() ? 1 : 2;
  while ($this->vd()) { echo 1; }
  if ($i > 2 && $this->vd()) { echo 1; }
  echo match (true) { $this->vd() => 1, default => 3 };
 } }
class F { private function iv(): void { echo 1; } /** @return false */ private function no(): bool { return false; }
 function a(bool $b, int $n): void { for ($i = 0, $this->iv(); $i < $n; $i++, $this->iv()) { echo 1; } }
 function b(bool $b, int $n): void { for ($i = 0; $i < $n; $i++, $b && $this->iv()) { echo 1; } }
 function c(bool $b, int $n): void { for ($b && $this->no(), $i = 0; $i < $n; $i++, $b && $this->no()) { echo 1; } }
 function d(bool $b, int $n): void { for ($b && $this->iv(), $i = 0; $i < $n; $i++) { echo 1; } }
 function e(bool $b, int $n): void { for ($i = 0; $i < $n; $i++, $b ? $this->iv() : $this->iv()) { echo 1; } }
 function f(int $n): void { for ($i = 0; $i < $n; $i++, strlen('a'), $i + 1) { echo 1; } }
 function g(int $n): void { for ($i = 0; $this->iv(), $i < $n; $i++) { echo 1; } }
}
