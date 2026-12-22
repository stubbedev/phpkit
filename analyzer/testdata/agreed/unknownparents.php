<?php
namespace Agreed\Unknownparents;
class C extends \Missing\P { const Z = 1;
 function __construct() { parent::__construct(); }
 function f(): string { $x = parent::f(); parent::$q; echo parent::X; echo parent::class; if (method_exists(parent::class, 'a')) { echo 1; } if ($this instanceof parent) { echo 1; } $o = new parent(); echo $this->foo(); echo self::bar(); $this->baz; return $x; }
 static function s(): void { parent::s(); $c = parent::s(...); }
}
class D extends C { function __construct() { parent::__construct(); parent::zed(); } }
class E extends D { function f(): string { return parent::f(); } }
trait T { function t(): void { parent::t(); parent::class; } }
class F extends \Missing\P { use T; }
