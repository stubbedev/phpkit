<?php
namespace Guardedancestors;
use function PHPStan\dumpType;
if (interface_exists(\No\Key::class)) { interface A extends \No\Key {} }
if (class_exists(\No\Cls::class)) { class B extends \No\Cls implements \No\Other {} }
if (interface_exists('No\Imp')) { enum E implements \No\Imp { case X; } }
if (class_exists(\No\Cls::class)) { interface A2 extends \No\Key {} } else { class B2 extends \No\Cls {} }
if (!class_exists(\No\Cls::class)) { return; }
class C2 extends \No\Cls { /** @var \No\Cls */ public $x; function f(\No\Cls $c): void { new \No\Cls; } }
function mk(): object { return new class extends \No\Cls2 {}; }
function mk2(): object { if (class_exists(\No\Cls2::class)) { return new class extends \No\Cls2 {}; } return new \stdClass; }
function mk3(): void { if (class_exists(\No\Cls2::class)) { try { mk(); } catch (\No\Cls2 $e) {} } }
class K { const MAX = 'a'; const NIL = 'b'; 
  static function m(string $u): static { return match ($u) { 'a' => new KA, 'b' => new KB, default => new static }; }
  static function m2(string $u): static { $r = match ($u) { 'a' => new KA, default => new static }; dumpType($r); return $r; }
  static function m3(string $u): static { $r = match ($u) { 'a' => new KA, 'b' => new KB }; dumpType($r); return $r; }
  static function m4(string $u): static { return new KA; }
  /** @param static|KA $p 
   *  @param KA $q 
   *  @param array<static|KA> $w */
  function m5($p, K $o, $q, $w): static { dumpType($p); if (rand(0,1)) { $o = $this; } else { $o = $q; } dumpType($o); dumpType($w); dumpType([$this, $q]); return $p; }
}
class KA extends K {}
class KB extends K {}
