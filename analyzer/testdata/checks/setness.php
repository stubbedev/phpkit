<?php
namespace Checks\Setness;

class P {
    public int $int = 0;
    public int $unset;
    public ?int $null = null;
    /** @var string */ public $doc;
    /** @var string */ public $docDefault = '';
    public $none;
    public static int $st = 1;
    public static int $stUnset;
    /** @var array<string, string> */ public static $cache = [];
    public ?P $next = null;
    public P $self;
    /** @var array{a: int, b?: int} */ public array $shape = ['a' => 1];
    public readonly int $ro;
    private int $ctor;
    private int $maybe;
    private \ArrayAccess $aa;
    public null $alwaysNull = null;
    public string $hooked { get => 'a'; }
    public function __construct(public int $promoted, public readonly int $promotedRo, private ?int $pn, bool $b) {
        $this->ctor = 1;
        if ($b) { $this->maybe = 1; }
    }
    public function m(): void {
        echo isset($this->ctor);
        echo isset($this->maybe);
        echo isset($this->int);
        echo isset($this->promoted);
        echo isset($this->promotedRo);
        echo isset($this->pn);
        echo $this->ctor ?? 2;
        echo empty($this->ctor);
        echo isset($this);
        $f = function () { echo isset($this->ctor); };
        $g = fn () => isset($this->ctor);
        echo isset($this->ctor->foo);
    }
    public static function s(): void {
        echo isset($this);
        echo isset(self::$st);
        echo isset(static::$stUnset);
        echo isset(static::$cache['a']);
        echo isset(static::$cache['a']['b']);
        echo isset(static::$cache[1]);
        echo empty(self::$st);
    }
}
/**
 * @param array{a: int, b?: int, n: ?int, s: array{x: string}} $shape
 * @param array<string, int> $map
 * @param list<int> $list
 * @param non-empty-string $nes
 * @param 'abc' $abc
 * @param int<1, 5> $pos
 * @param array<int> $arr
 */
function f(P $p, ?P $q, array $shape, array $map, array $list, $nes, string $abc, int $pos, array $arr, string $str, int $i, mixed $m, ?int $ni, \ArrayObject $ao, object $o, ?array $na, bool $b, \stdClass $std): void {
    echo isset($p);
    echo isset($ni);
    echo isset($m);
    echo isset($p->int);
    echo isset($p->unset);
    echo isset($p->null);
    echo isset($p->doc);
    echo isset($p->docDefault);
    echo isset($p->none);
    echo isset($p->next);
    echo isset($p->next->int);
    echo isset($p->next->next);
    echo isset($p->self->int);
    echo isset($p->self->next->int);
    echo isset($p->shape);
    echo isset($p->shape['a']);
    echo isset($p->shape['b']);
    echo isset($p->shape['c']);
    echo isset($p->ro);
    echo isset($p->promoted);
    echo isset($p->promotedRo);
    echo isset($p->undefined);
    echo isset($p->alwaysNull);
    echo isset($p->hooked);
    echo isset($q->int);
    echo isset($q->null);
    echo isset($q?->int);
    echo isset($p?->int);
    echo isset($p?->int->x);
    echo isset($shape['a']);
    echo isset($shape['b']);
    echo isset($shape['n']);
    echo isset($shape['s']);
    echo isset($shape['s']['x']);
    echo isset($shape['s']['y']);
    echo isset($shape['z']);
    echo isset($shape['z']['y']);
    echo isset($shape['a']['y']);
    echo isset($map['a']);
    echo isset($map[1]);
    echo isset($map['1']);
    echo isset($map[$i]);
    echo isset($map[$i]['a']);
    echo isset($map['a']['b']);
    echo isset($list[0]);
    echo isset($list['a']);
    echo isset($list[$str]);
    echo isset($list[-1]);
    echo isset($arr['x']);
    echo isset($str[0]);
    echo isset($str['x']);
    echo isset($str[$str]);
    echo isset($abc[1]);
    echo isset($abc[5]);
    echo isset($i['a']);
    echo isset($i->foo);
    echo isset($m['a']);
    echo isset($m->a);
    echo isset($ao['x']);
    echo isset($o->x);
    echo isset($std->x);
    echo isset($std->x['a']);
    echo isset($na['x']);
    echo isset($undef);
    echo isset($undef['a']);
    echo isset($undef->a);
    echo isset($undef['a']->b);
    if ($b) { $may = 1; $mayn = null; }
    echo isset($may);
    echo isset($mayn);
    $null = null;
    echo isset($null);
    echo isset($null['a']);
    echo isset($_GET);
    echo isset($_GET['a']);
    echo isset($_SESSION);
    echo isset($_SESSION['a']);
    echo isset($GLOBALS['a']);
    echo isset(P::$st);
    echo isset(f(...)['a']);
    if (isset($map['q'])) {
        echo isset($map['q']);
        echo isset($map['q']['r']);
    }
    if (isset($p->null)) {
        echo isset($p->null);
    }
    if ($p->unset > 3) {
        echo isset($p->unset);
    }
}
function e(P $p, ?P $q, string $s, int $i): void {
    $one = 1; $zero = 0;
    echo empty($one);
    echo empty($zero);
    echo empty($p);
    echo empty($q);
    echo empty($s);
    echo empty($p->int);
    echo empty($p->self);
    echo empty($p->next);
    echo empty($p->next->self);
    echo empty($p->shape);
    echo empty($p->shape['a']);
    echo empty($p->shape['c']);
    echo empty($undef);
    echo empty($p->alwaysNull);
    echo empty(new P(1, 1, 1, true));
    echo empty(null);
    echo empty('a');
    echo empty(strlen($s));
    echo empty($p?->self);
    echo empty(P::$cache);
}
function c(P $p, ?P $q, string $s, int $i, ?int $ni): void {
    echo $p ?? 1;
    echo $undef ?? 1;
    echo $undef['a'] ?? 1;
    echo $p->int ?? 1;
    echo $p->unset ?? 1;
    echo $p->doc ?? 1;
    echo $p->docDefault ?? 1;
    echo $p->none ?? 1;
    echo $p->next->int ?? 1;
    echo $p->self->int ?? 1;
    echo $p->self->docDefault ?? 1;
    echo $q->docDefault ?? 1;
    echo null ?? 1;
    echo $p->alwaysNull ?? 1;
    echo $p->shape['a'] ?? 1;
    echo $p->shape['c'] ?? 1;
    echo $p?->self ?? 1;
    echo $q?->self ?? 1;
    echo $q?->next ?? 1;
    echo $q?->next->int ?? 1;
    echo P::$st ?? 1;
    echo P::$stUnset ?? 1;
    echo $s['a'] ?? 1;
    echo $i['a'] ?? 1;
    echo $_GET ?? 1;
    echo $p->promoted ?? 1;
    echo $p->promotedRo ?? 1;
    echo c(...) ?? 1;
    echo f(...)->x ?? 1;
    $n = null;
    echo $n ?? 1;
    $p->next ??= $p;
    $p->int ??= 1;
    $u2 ??= 1;
    $n ??= 2;
    $ar = [];
    $ar['x'] ??= 1;
    $ar['x'] ??= 2;
    echo $ar['x']['y'] ?? 2;
}
echo isset($top);
$t = 1;
echo isset($t);
echo isset($this);
echo $argv ?? 1;
