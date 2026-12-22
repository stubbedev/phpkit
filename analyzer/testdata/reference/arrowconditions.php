<?php
namespace ArrowConditions;
class V {
 /** @return false */ private function no(): bool { return false; }
 /** @return null */ private function nu(): ?int { return null; }
 private function iv(): void { echo 1; }
 /** @param callable(): void $d
  * @param callable(): false $f */
 function a(callable $d, callable $f, bool $b): void {
  $x = [
   fn (): bool => $b && $this->no(),
   fn (): bool => $b && $this->nu(),
   fn (): bool => $b && $this->iv(),
   fn (): bool => $b && $f(),
   fn (): bool => $b && $d(),
   fn () => $b && $d(),
   fn () => $d() && $b,
   fn () => $d() ? 1 : 2,
   fn () => !$d(),
   function () use ($b, $d) { return $b && $d(); },
   function () use ($d) { if ($d()) { return 1; } return 2; },
   fn () => $b && 0,
   fn () => $b || $d(),
   fn () => (bool) ($b && $d()),
   fn () => [$b && $d()],
   fn () => ($b && $d()) === true,
  ];
 }
 /** @param callable(): void $d */
 function st(callable $d, bool $b): void {
  $b && $this->no();
  $b && $d();
  $b || $d();
  $b and $this->no();
  $this->no() && $b;
  $b && 0;
  $b && $b && $this->no();
  ($b && $this->no()) || $this->y($b);
  $q = fn () => $b && $b && $this->no();
  $b ? $this->no() : $d();
  for ($b && $this->no(); $b; $b && $this->no()) { echo 1; }
 }
 /** @param callable(): void $d */
 function z(callable $d, bool $b): bool { return $b && $d(); }
 function y(bool $b): bool { return $b && $this->iv(); }
}
