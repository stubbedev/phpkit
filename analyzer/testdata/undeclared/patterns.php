<?php

namespace Undeclared\Patterns;

trait Keeps
{
    private static $kept = 0;
    private $items = [];
    protected $own = 1;

    public static function keep()
    {
        self::$kept++;
        static::$kept += 0.5;
        return self::$kept;
    }

    private function add($item)
    {
        $this->items[] = $item;
        return count($this->items);
    }

    public function items()
    {
        $items = $this->items;
        $kept = self::$kept;
        return $items;
    }
}

class KeepsNumbers
{
    use Keeps;

    public function run()
    {
        $added = $this->add(1);
        $this->items();
        self::$kept = 'x';
        self::keep2();
    }

    private static function keep2()
    {
        $kept = self::$kept;
        self::$kept = 1;
    }
}

class KeepsStrings
{
    use Keeps;

    public function run()
    {
        $added = $this->add('a');
        $this->items['k'] = null;
        $this->items();
    }
}

final class Nested
{
    private $rows = [['a' => 1], ['a' => 2]];
    private $deep = ['x' => ['y' => 1]];
    private $cell = [[1]];
    private $built = [];
    private $global = 1;
    private $objects;
    private $closure;
    private $counter = 0;
    private $late;
    private $flag = false;
    private $mode = 1;

    public function change()
    {
        foreach ($this->rows as $i => &$row) {
            $row['b'] = $i;
            foreach ($row as &$value) {
                $value = "v$value";
            }
            unset($value);
        }
        unset($row);
        $deep = &$this->deep['x']['y'];
        $deep = 'deep';
        unset($deep);
        [[$this->cell[0][0]]] = [['x']];
        $GLOBALS['undeclaredPatterns'] = &$this->global;
        $GLOBALS['undeclaredPatterns'] = 'x';
        $this->objects = new \SplObjectStorage();
        $this->objects[$this] = 1;
        $this->closure = function ($n) {
            $this->counter += $n;
            return $this->counter;
        };
        ($this->closure)(1);
        ($this->closure)(1.5);
        call_user_func($this->closure, 2);
        $this->build('a.b', 1);
        $this->build('c', 'x');
        $this->flag = $this->flag || $this->build('d', null);
        $this->mode |= 4;
        $this->mode = $this->mode ^ 1;
        $this->mode = "$this->mode";
    }

    private function build($path, $value)
    {
        $path = $path;
        $value = $value;
        $at = &$this->built;
        foreach (explode('.', $path) as $key) {
            $at = &$at[$key];
        }
        $at = $value;
    }

    private function __clone()
    {
        $this->late = 'cloned';
    }

    public function copy()
    {
        $copy = clone $this;
        $late = $copy->late;
        return $late;
    }

    public function read()
    {
        $rows = $this->rows;
        $deep = $this->deep;
        $cell = $this->cell;
        $built = $this->built;
        $global = $this->global;
        $objects = $this->objects;
        $counter = $this->counter;
        $late = $this->late;
        $flag = $this->flag;
        $mode = $this->mode;
    }
}

final class Calls
{
    private $log = [];

    public function run()
    {
        $this->named(b: 'x', a: 1);
        $this->rest(1, 'a', 2.5);
        $this->rest(...['first' => 'named']);
        $this->{'spelled'}(1);
        $name = 'dynamic';
        $this->$name('x');
        $this->dynamic(1);
        $bound = $this->bound(...);
        $bound('x');
        $this->bound(1);
        (clone $this)->cloned('x');
        $this->cloned(1);
        $class = static::class;
        $class::statically('x');
        self::statically(1);
        (new self())->created('x');
        $this->created(1);
        $this?->nullsafe('x');
        $this->nullsafe(1);
        $sorted = [3, 1];
        usort($sorted, fn($a, $b) => $this->compare($a, $b));
        $mapped = array_map(fn($x) => $this->mapped($x), ['a', null]);
        $lazy = $this->lazily();
        foreach ($lazy as $k => $v) {
            $this->consumed($k, $v);
        }
        $this->chained(1)->chained('x')->chained(null);
        $this->recursive([1, [2, ['x']]]);
        try {
            $this->thrown(new \LogicException());
        } catch (\Exception $e) {
            $this->thrown($e->getPrevious());
        }
        static function () {
            self::statically(2.5);
        };
        (static fn() => self::statically(null))();
    }

    private function named($a, $b)
    {
        $a = $a;
        $b = $b;
    }

    private function rest($first, ...$rest)
    {
        $first = $first;
        $rest = $rest;
    }

    private function spelled($value)
    {
        $value = $value;
    }

    private function dynamic($value)
    {
        $value = $value;
    }

    private function bound($value)
    {
        $value = $value;
    }

    private function cloned($value)
    {
        $value = $value;
    }

    private static function statically($value)
    {
        $value = $value;
    }

    private function created($value)
    {
        $value = $value;
    }

    private function nullsafe($value)
    {
        $value = $value;
    }

    private function compare($a, $b)
    {
        $a = $a;
        return $a <=> $b;
    }

    private function mapped($x)
    {
        $x = $x;
        return $x;
    }

    private function lazily()
    {
        yield 'a' => 1;
        yield from ['b' => 'x', 'c' => null];
        yield 2.5;
    }

    private function consumed($k, $v)
    {
        $k = $k;
        $v = $v;
    }

    private function chained($value)
    {
        $value = $value;
        $this->log[] = $value;
        return $this;
    }

    private function recursive($value)
    {
        $value = $value;
        $this->log[] = $value;
        if (is_array($value)) {
            return array_map([$this, 'recursive'], $value);
        }
        return $value;
    }

    private function thrown($e)
    {
        $e = $e;
        if ($e) {
            throw $e;
        }
    }

    public function log()
    {
        $log = $this->log;
    }
}

function mapsItself($value)
{
    if (is_array($value)) {
        return array_map(__FUNCTION__, $value);
    }
    return 1;
}

function mapsItselfByName($value)
{
    return is_array($value) ? array_map('Undeclared\Patterns\mapsItselfByName', $value) : null;
}

function closureOfItself($n)
{
    $down = function ($n) use (&$down) {
        return $n > 0 ? $down($n - 1) : 'done';
    };
    $result = $down($n);
    return $result;
}

function alternates($n)
{
    return $n ? alternatesToo($n - 1) : 1;
}

function alternatesToo($n)
{
    return $n ? alternates($n - 1) : 'x';
}

function shifts($n)
{
    $items = [1, 2];
    while ($n-- > 0) {
        array_unshift($items, "x$n");
        array_pop($items);
    }
    return $items;
}

function reads($data)
{
    $name = $data['name'] ?? 'none';
    $first = $data[0] ?? null;
    return [$name => $first];
}

function parsed($text)
{
    if (sscanf($text, '%d-%s', $n, $s) === 2) {
        return [$n, $s];
    }
    return $n;
}

function converts($value)
{
    if (is_scalar($value)) {
        settype($value, 'integer');
    }
    return $value;
}

function defaults($value = 1, $other = null)
{
    $value = $value ?: 2;
    $other ??= [];
    return [$value, $other];
}

function negatives($text)
{
    return [+$text, -$text, $text ** 2, $text / 2, intdiv(7, 2), 7 <=> $text, $text . 1, !$text];
}

function untilThrow($n)
{
    try {
        if ($n) {
            throw new \RuntimeException('x');
        }
        $made = 1;
    } catch (\RuntimeException $e) {
        $made = $e;
    } finally {
        $other = 2;
    }
    return $made;
}

function unsets()
{
    $made = 1;
    unset($made);
    return @$made;
}

function listed()
{
    [$a, , $b] = [1, 2, 'x'];
    [$b, $a] = [$a, $b];
    return $a;
}

function uses()
{
    KeepsNumbers::keep();
    (new KeepsNumbers())->run();
    $kept = KeepsNumbers::keep();
    (new KeepsStrings())->run();
    $kept = KeepsStrings::keep();
    $nested = new Nested();
    $nested->read();
    $nested->change();
    $nested->read();
    $nested->copy();
    $nested->change();
    $nested->read();
    $calls = new Calls();
    try {
        $calls->run();
    } catch (\Exception $e) {
    }
    $calls->log();
}

function usesFunctions()
{
    $made = mapsItself([1, [2]]);
    $made = mapsItself(1);
    $made = mapsItselfByName([1, [2]]);
    $made = mapsItselfByName(1);
    $made = closureOfItself(3);
    $made = alternates(0);
    $made = alternates(1);
    $made = alternates(6);
    $made = shifts(0);
    $made = shifts(5);
    $made = reads(['name' => 'a', 0 => 1]);
    $made = reads(['name' => '5']);
    $made = parsed('1-a');
    $made = parsed('x');
    $made = converts('5');
    $made = defaults();
    $made = defaults('a', 'b');
    $made = defaults(0);
    $made = negatives('4');
    $made = negatives(3);
    $made = negatives(PHP_INT_MAX);
    $made = untilThrow(0);
    $made = untilThrow(1);
    $made = unsets();
    $made = listed();
}
