<?php
namespace Agreed\Voidmagic;
class T1 { /** @return bool */ public function __construct(string $x) { if ($x === 'a') { return true; } return; } }
class T2 { public function __construct(string $x) { if ($x === 'a') { return true; } } }
class T3 { /** @return void */ public function __construct(string $x) { if ($x === 'a') { return true; } } }
class T4 { /** @return bool */ public function __construct(string $x) { if ($x === 'a') { return 'x'; } } }
class T5 { /** @return bool */ public function __destruct() { return; } }
class T6 { /** @return bool */ public function T6() { return; } }
$t = new T1('a'); $z = $t->__construct('a'); var_dump($z);
