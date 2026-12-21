<?php
namespace Checks\UnreadProperties;
class A {
    private int $unused = 0;
    private int $assigned;
    private array $dimWritten = [];
    /** @var array<int> */ private $dimDoc = [];
    private $dimUntyped = [];
    private $dimUntyped2;
    private int $compound = 0;
    private string $concat = '';
    private int $inc = 0;
    private int $dec = 0;
    private ?int $coalesced = null;
    private int $destructured;
    private int $destructuredKey;
    private int $looped;
    private int $loopKey;
    private $refLocal;
    private $refSource = 1;
    private int $isset = 1;
    private int $emptied = 1;
    private int $unsetted = 1;
    private array $unsetDim = [];
    private static int $static = 0;
    private static int $staticRead = 0;
    private static array $staticDim = [];
    private int $viaOther = 0;
    private int $chained = 0;
    private int $usedValue = 0;
    private \stdClass $nested;
    private int $inClosure = 0;
    private int $byRefArg = 0;
    private int $arrayRef = 0;
    private int $static2 = 0;
    private readonly int $ro;
    private int $dimNested = 0;
    private array $dimAccess = [];
    private int $caught = 0;
    private array $dimCompound = [];
    private array $dimInc = [];
    private array $spreadAppend = [];
    private int $incUsed = 0;
    public function __construct(private int $promoted, private int $promotedRead, private int $promotedParam, private int $promotedAssigned, private array $promotedDim) {
        echo $promotedParam;
        $this->promotedAssigned = 1;
        $this->promotedDim[] = 2;
        $this->ro = 1;
    }
    public function m(self $o, array $in): void {
        $this->assigned = 1;
        $this->dimWritten[] = 1; $this->dimWritten['a']['b'] = 1;
        $this->dimDoc[] = 1;
        $this->dimUntyped[] = 1;
        $this->dimUntyped2[] = 1;
        $this->compound += 1;
        $this->concat .= 'a';
        $this->inc++;
        --$this->dec;
        $this->coalesced ??= 1;
        [$this->destructured, 'k' => $this->destructuredKey] = $in;
        foreach ($in as $this->loopKey => $this->looped) {}
        $local = 1;
        $this->refLocal = &$local;
        $r = &$this->refSource;
        echo isset($this->isset);
        echo empty($this->emptied);
        unset($this->unsetted);
        unset($this->unsetDim['a']);
        self::$static = 1;
        echo self::$staticRead;
        static::$staticDim[] = 1;
        $o->viaOther = 1;
        $x = $this->chained = 1;
        echo $this->usedValue = 3;
        $this->nested->foo = 1;
        $f = function () { $this->inClosure = 1; };
        \preg_match('/a/', 'b', $this->byRefArg);
        $arr = [&$this->arrayRef];
        $in[$this->dimNested] = 1;
        $this->dimAccess['x']->foo = 1;
        try { $f(); } catch (\Exception $e) { $this->caught = 1; }
        echo $this->promotedRead;
        $this->dimCompound['a'] .= 'x';
        $this->dimInc['a']++;
        $this->spreadAppend = [...$this->spreadAppend, 1];
        echo $this->incUsed++;
    }
}
class Dyn { private int $a = 1; private int $b = 2; public function m(string $n): void { $this->a = 3; echo $this->$n; } }
class Dyn2 { private int $a = 1; private int $b = 2; public function m(): void { $n = 'a'; echo $this->$n; } }
class Vars { private int $a = 1; public function m(): array { return get_object_vars($this); } }
class Arr { private int $a = 1; public function m(): array { return (array) $this; } }
trait Tr { private int $t = 1; private int $rt = 1; public function read(): int { return $this->rt + $this->c; } }
class UsesTr { use Tr; private int $c = 1; private int $d = 1; private int $rt = 1; }
enum En { case A; }
$x = new class { private int $anon = 1; };
class Copy { public function __construct(private int $p, private int $q) {} public function with(): self { return new self($this->p, $this->p); } }
class Other { private int $s = 1; public function m(A $a, \stdClass $s, $m): void { echo $s->s; } }
class Other2 { private int $s = 1; public function m(A $a, \stdClass $s, $m): void { echo $m->s; } }
abstract class Abs { private int $h { get => 1; } private int $k = 1 { get => $this->k; } }
