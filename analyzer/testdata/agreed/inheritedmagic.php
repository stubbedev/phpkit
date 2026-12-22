<?php
namespace Agreed\Inheritedmagic;
class A { public function __debugInfo(): array { return []; } }
interface I {
 /** @return array */
 public function __debugInfo(): array; }
interface J { public function __debugInfo(): array; }
class B implements I { public function __debugInfo(): array { return []; } }
class C implements J { public function __debugInfo(): array { return []; } }
interface K {
 /** Text. */
 public function __debugInfo(): array; }
class D implements K { public function __debugInfo(): array { return []; } }
class E { public function __debugInfo() { return []; } }
class F extends A { public function __debugInfo(): array { return []; } }
