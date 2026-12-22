<?php

namespace App\Points;

function output(): void { echo 1; }
function maybe(): int { return 1; }
/** @phpstan-impure */
function dirty(): int { echo 1; return 1; }
/** @phpstan-pure */
function clean(): int { return 1; }
/** @phpstan-pure
 * @throws \Exception */
function cleanVoid(int $a): void { if ($a) { throw new \Exception(); } }

class Box
{
    public int $value = 1;
    public static int $shared = 1;
    /** @var array<string, int> */
    public array $items = [];
    /** @phpstan-pure */
    public function __construct(int $value) { $this->value = $value; }
    public function plain(): int { return 1; }
    /** @phpstan-pure */
    public function clean(): int { return 1; }
    /** @phpstan-impure */
    public function dirty(): int { return 1; }
    public function void(): void { echo 1; }
    public static function make(): self { return new self(1); }
    public function __toString(): string { return 'x'; }
    /** @phpstan-pure */
    public function writes(): int
    {
        $this->value = 2;
        $this->items['a'] = 2;
        $this->value++;
        $this->value += 1;
        unset($this->items['a']);
        unset($this->value);
        [$this->value] = [1];
        foreach ([1] as $this->value) {}
        $x = &$this->value;
        self::$shared = 1;
        $y = self::$shared;
        self::$shared++;
        return $x + $y;
    }
}

class NoConstructor {}
class Late { public function __construct() {} }
class Loud { /** @phpstan-impure */ public function __construct() { echo 1; } }

/** @phpstan-pure */
function syntax(int $a, Box $b, string $name): int
{
    echo 'x';
    print 'x';
    eval('1;');
    include 'x.php';
    require_once 'x.php';
    global $g;
    static $s = 1;
    $x = $_GET['a'];
    $_GET['b'] = 1;
    unset($_GET['c']);
    $l = `ls`;
    $l = shell_exec('ls');
    $b->value = 1;
    $local = [];
    $local['a'] = 1;
    $r = &$local;
    $r = &$b->value;
    $b->value = &$local;
    $GLOBALS['x'] = 1;
    unset($b->value, $local);
    ?>text<?php
    return $a;
}

/** @phpstan-pure
 * @return \Generator<int> */
function gen(): \Generator
{
    yield 1;
    yield from [1];
}

/** @phpstan-pure */
function stops(int $a): int
{
    if ($a) {
        exit(1);
    }
    die('x');
}

/** @phpstan-pure */
function unreachable(int $a): int
{
    return $a;
    echo 1;
}

/** @phpstan-pure
 * @param pure-callable(): int $pc
 * @param callable(): int $c
 * @param \Closure(): int $cl
 * @param class-string $class */
function calls(int $a, Box $b, callable $c, \Closure $cl, callable $pc, string $class, string $name, mixed $m, object $o): int
{
    output();
    maybe();
    dirty();
    clean();
    cleanVoid(1);
    $b->plain();
    $b->clean();
    $b->dirty();
    $b->void();
    Box::make();
    $b->nothing();
    nothing();
    $c();
    $cl();
    $pc();
    $name();
    $m();
    $m->x();
    $o->x();
    $b->$name();
    new Box(1);
    new NoConstructor();
    new Late();
    new Loud();
    new Missing();
    new $class();
    new class {};
    new class { public function __construct() { echo 1; } };
    $f = function () { echo 1; };
    $f();
    $g = fn () => 1;
    $g();
    $t = "a$b";
    $t = (string) $b;
    $t = 'a' . $b;
    (function (): int { return 1; })();
    (function (): int { echo 1; return 1; })();
    clone $b;
    return 1;
}

/** @phpstan-pure
 * @param list<int> $list */
function builtins(array $list, string $s, \DateTimeInterface $d, \ArrayObject $ao, callable $c): int
{
    strlen($s);
    time();
    rand();
    random_int(1, 2);
    file_get_contents($s);
    file_put_contents($s, $s);
    sort($list);
    array_push($list, 1);
    preg_match('/a/', $s, $m);
    preg_match('/a/', $s);
    json_encode($s);
    json_decode($s);
    trigger_error('x');
    error_log('x');
    array_map($c, $list);
    array_map(fn (int $i) => $i, $list);
    array_map(function (int $i) { echo $i; return $i; }, $list);
    array_map('strlen', [$s]);
    array_map('time', [$s]);
    usort($list, fn ($a, $b) => $a <=> $b);
    usort($list, $c);
    var_dump($s);
    print_r($s);
    print_r($s, true);
    var_export($s, true);
    printf('x');
    sprintf('x');
    header('x');
    ini_get('x');
    ini_set('x', 'y');
    getenv('x');
    putenv('x');
    spl_object_id($d);
    mb_strlen($s);
    setlocale(LC_ALL, '0');
    unserialize($s);
    is_callable($s);
    class_exists($s);
    function_exists($s);
    constant($s);
    define('X', 1);
    array_shift($list);
    current($list);
    reset($list);
    usleep(1);
    fopen($s, 'r');
    file_exists($s);
    is_file($s);
    parse_str($s, $out);
    str_replace('a', 'b', $s);
    str_replace('a', 'b', $s, $count);
    call_user_func($c);
    call_user_func('strlen', $s);
    iterator_to_array($ao);
    date('Y');
    strtotime('now');
    mktime(1);
    curl_init();
    $d->format('Y');
    $d->getTimestamp();
    $ao->count();
    $ao->append(1);
    new \DateTime();
    new \DateTimeImmutable('now');
    new \ArrayObject([]);
    new \Exception('x');
    new \stdClass();
    \DateTime::createFromFormat('Y', $s);
    return 1;
}
