<?php
namespace Checks\PropertyDocs;
interface HasProp { public int $hp { get; } }
/** @template TV */
class Base {
    /** @var string */ protected $html;
    /** @var string|int */ protected $wide;
    /** @var string */ protected $narrow;
    protected $none;
    protected $none2;
    /** @var string */ protected $doc2;
    protected string $nat;
    protected string $natDoc;
    /** @var non-empty-string */ protected string $nes;
    /** @var string */ private $priv;
    /** @var TV */ protected $tv;
    /** @var array<string, int> */ protected array $arr;
    /** @var list<int> */ protected array $list;
    /** @var static|null */ protected $st;
    /** @var array */ protected $plain;
    /** @var mixed */ protected $mx;
    /** @var class-string */ protected $cs;
    /** @var array<int, string> */ protected static $stat = [];
    /** @var int */ public $pub;
    /** @var callable|null */ protected $cb;
}
/** @extends Base<int> */
class Child extends Base {
    /** @var string|int */ protected $html;
    /** @var string */ protected $wide;
    /** @var int */ protected $narrow;
    /** @var string */ protected $none;
    protected $none2;
    protected $doc2;
    protected string $nat;
    /** @var non-empty-string */ protected string $natDoc;
    protected string $nes;
    /** @var int */ private $priv;
    /** @var string */ protected $tv;
    /** @var array<int> */ protected array $arr;
    /** @var array<int> */ protected array $list;
    /** @var self|null */ protected $st;
    /** @var array<string> */ protected $plain;
    /** @var int */ protected $mx;
    /** @var string */ protected $cs;
    /** @var array<int, int> */ protected static $stat = [];
    /** @var string */ public $pub;
    /** @var \Closure|null */ protected $cb;
}
class GrandChild extends Child {
    /** @var int|float */ protected $html;
    /** @var int */ protected $narrow;
    /** @var string */ protected $tv;
}
class Raw extends Base {
    /** @var string */ protected $tv;
    /** @var string|null */ protected $html = null;
}
class Impl implements HasProp { /** @var string */ public int $hp = 1; }
class Impl2 implements HasProp { /** @var positive-int */ public int $hp = 1; }
class D {
    /** @var string */ public int $a = 1;
    /** @var int|string */ public int $b = 1;
    /** @var positive-int */ public int $c = 1;
    /** @var string|null */ public ?int $d = null;
    /** @var self */ public \stdClass $e;
    /** @var \Countable */ public \Iterator $f;
    /** @var array<int>|null */ public array $g = [];
    /** @var int|null */ public int $h = 1;
    /** @var \Traversable<int> */ public iterable $i;
    /** @var array<int> */ public iterable $j;
    /** @var float */ public float $k = 1.0;
    /** @var int */ public float $l = 1.0;
    /** @var callable */ public \Closure $m;
    /** @var Undefined */ public int $n = 1;
    public function __construct(/** @var string */ public int $p, /** @var string|null */ public ?string $q) {}
}
trait Tr { /** @var int|string */ protected $html; }
class UsesTr extends Base { use Tr; }
/** @template T of object */
class G { /** @var T */ public object $o; /** @var T */ public \stdClass $o2; }
