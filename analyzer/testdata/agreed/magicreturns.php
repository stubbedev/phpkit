<?php
namespace Agreed\Magicreturns;
class A { function __sleep() { return []; } function __serialize() { return []; } function __debugInfo() { return []; } function __isset($n) { return true; } function __unserialize($d) {} function __wakeup() {} function __clone() {} static function __set_state($x) { return new self; } function __toString() { return ''; } function __unset($n) {} function __get($n) { return 1; } function __set($n, $v) {} function __invoke() { return []; } }
class B { function __sleep(): array { return []; } function __serialize(): array { return []; } function __debugInfo(): ?array { return []; } function __unserialize(array $d): void {} static function __set_state(array $x): object { return new self; } }
class C { /** @return array */ function __sleep() { return []; } /** @return array */ function __debugInfo() { return []; } /** @return array */ function __serialize() { return []; } }
trait T { function __sleep() { return []; } function __debugInfo() { return []; } function __serialize(): array { return []; } }
class D { use T; }
