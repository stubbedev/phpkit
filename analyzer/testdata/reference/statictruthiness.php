<?php
namespace Statictruthiness;
use function PHPStan\dumpType;
class K {
  /** @param KA $q
   *  @param static $st */
  function m5(string $u, $q, $st): void {
    dumpType(match ($u) { 'a' => new KA, default => new static });
    dumpType($u ? new KA : new static);
    dumpType($u ? $q : new static);
    dumpType($u ? new KA : $st);
    dumpType($u ? $q : $st);
    dumpType($u ? new KA : $this);
    $x = new KA; dumpType($x);
    dumpType($u ? $x : new static);
    $y = new static; dumpType($y);
    dumpType($u ? $x : $y);
    dumpType($u ? $x : $st);
    dumpType($u ? $q : $y);
    dumpType([new KA, new static]);
    dumpType($u ? new static : new KA);
    if ($u) { $z = new KA; } else { $z = new static; } dumpType($z);
    dumpType($u ? new K : new KA);
    dumpType($u ? new K : new static);
    dumpType($u ? new K : $st);
    dumpType($u ? new K : $this);
    dumpType($u ? new \stdClass : new static);
    dumpType($u ? new FF : new FF);
    dumpType($u ? new KF : new static);
    dumpType($u ? new KA : ($u === 'a' ? new KB : new static));
    dumpType($u ? null : ($u === 'a' ? new KB : new static));
  }
  /** @return static */ function r1(int $i) { if ($i) { return new KA; } return $i ? new KA : new static; }
}
class KA extends K {}
class KB extends K {}
final class KF extends K {}
final class FF extends K { function a(): void { dumpType(rand() ? new FF : new static); dumpType(rand() ? new self : new static); dumpType(rand() ? new self : $this); } }
