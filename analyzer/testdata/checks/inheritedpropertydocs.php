<?php
namespace Checks\InheritedPropertyDocs;
class B { /** @var string */ protected $html; /** @var string */ protected $h2; }
trait Tr { /** @var int|string */ protected $html; /** @var string */ protected int $x; }
trait Unused { /** @var string */ protected int $y; }
class UsesTr extends B { use Tr; }
class Promo extends B { public function __construct(/** @var int */ protected $html) {} }
class Promo2 extends B {
  /** @param int $html */
  public function __construct(protected $html) {} }
class Mid extends B {}
class Low extends Mid { /** @var int */ protected $html; }
interface HI { /** @var string */ public $a { get; } }
class HImpl implements HI { /** @var int */ public $a = 1; }
$x = new class extends B { /** @var int */ protected $html; };
