<?php

namespace Undeclared\Members;

final class Magic
{
    private $unset = 1;
    private $set = 1;

    public function drop()
    {
        unset($this->unset);
    }

    public function __get(string $name)
    {
        return $name;
    }

    public function read()
    {
        $unset = $this->unset;
        $set = $this->set;
    }
}

final class Settles
{
    private $settled = 1;
    private $swapped = [3, 'b' => 1];
    private $reset = ['a' => 1];

    public function read()
    {
        settype($this->settled, 'array');
        $settled = $this->settled;
        ksort($this->swapped);
        $swapped = $this->swapped;
        array_push($this->reset, 'x', 1.5);
        $popped = array_shift($this->reset);
        $reset = $this->reset;
        array_splice($this->reset, 0, 1, [[1]]);
        $reset = $this->reset;
    }
}

class Late
{
    private static $late = 1;
    private static $own = 1;

    public static function change()
    {
        static::$late = 'x';
        self::$own .= 'x';
    }

    public static function read()
    {
        $late = static::$late;
        $own = self::$own;
    }
}

trait First
{
    private $shared = 1;

    private function first()
    {
        return $this->shared;
    }
}

trait Second
{
    use First {
        first as private second;
    }

    public function read()
    {
        $first = $this->first();
        $second = $this->second();
        $shared = $this->shared;
    }
}

final class Adapted
{
    use Second;

    public function change()
    {
        $this->shared = 'x';
    }
}

final class Parser
{
    private $position = 0;
    private $tokens = [];
    private $errors;
    private $depth = 0;

    public function parse(string $code)
    {
        $this->tokens = str_split($code . '1+(2');
        $this->position = 0;
        $tree = $this->sum();
        $errors = $this->errors;
        $position = $this->position;
        $tokens = $this->tokens;
        $depth = $this->depth;
        return $tree;
    }

    private function sum()
    {
        $left = $this->unit();
        while ($this->next('+')) {
            $left = ['+', $left, $this->unit()];
        }
        return $left;
    }

    private function unit()
    {
        try {
            $this->depth++;
            if ($this->depth > 5) {
                return null;
            }
            if ($this->next('(')) {
                $sum = $this->sum();
                if (!$this->next(')')) {
                    $this->fail("no ')'", $this->position);
                }
                return $sum;
            }
            if (!isset($this->tokens[$this->position])) {
                $this->fail('end', null);
                return false;
            }
            return $this->tokens[$this->position++];
        } finally {
            $this->depth--;
        }
    }

    private function next($token)
    {
        $token = $token;
        if (($this->tokens[$this->position] ?? null) !== $token) {
            return false;
        }
        $this->position++;
        return true;
    }

    private function fail($message, $at)
    {
        $message = $message;
        $at = $at;
        $this->errors[$at][] = $message;
    }
}

final class Generates
{
    private $given;
    private $keys = [];

    public function run()
    {
        foreach ($this->pairs(3) as $key => $value) {
            $this->given = $value;
            $this->keys[] = $key;
        }
        $given = $this->given;
        $keys = $this->keys;
        $returned = $this->pairs(1);
    }

    private function pairs($count)
    {
        for ($i = 0; $i < $count; $i++) {
            $sent = yield "k$i" => $i / 2;
        }
        return $count;
    }
}

final class Copies
{
    private $origin;
    private $list = [];
    private $state = 'new';

    public function copy()
    {
        $copy = clone $this;
        $copy->origin = $this;
        $copy->list = array_merge($this->list, [$copy]);
        $copy->state = $copy->state === 'new' ? 1 : null;
        return $copy;
    }

    public function read()
    {
        $origin = $this->origin;
        $list = $this->list;
        $state = $this->state;
        $later = $this->copy()->copy();
        $state = $later->state;
        $origin = $later->origin;
    }
}

final class Counter
{
    private $count = '9';
    private $letters = 'Az';
    private $nothing;
    private $sum = 0;

    public function step(array $given)
    {
        $this->count++;
        $this->letters++;
        $this->nothing++;
        foreach ($given as $one) {
            $this->sum += is_numeric($one) ? $one : 0;
        }
        $count = $this->count;
        $letters = $this->letters;
        $nothing = $this->nothing;
        $sum = $this->sum;
    }
}

final class Held
{
    private $held;

    public function run(int $times)
    {
        $add = function ($by, $with = null) {
            $by = $by;
            $with = $with;
            return $this->held = $by;
        };
        $added = $add($times);
        $added = $add('x', 1);
        $held = $this->held;
        $twice = fn($x) => $x . 'a';
        $twice(1);
        $mapped = array_map(fn($y) => [$y], [1, 2]);
    }
}

function usesMagic()
{
    $magic = new Magic();
    $magic->read();
    $magic->drop();
    $magic->read();
}

function usesSettles()
{
    $settles = new Settles();
    $settles->read();
    $settles->read();
}

function usesLate()
{
    Late::read();
    Late::change();
    Late::read();
}

function usesAdapted()
{
    $adapted = new Adapted();
    $adapted->change();
    $adapted->read();
}

function usesParser()
{
    $parser = new Parser();
    $parser->parse('1+(a+2)+(');
    $parser->parse('((1+2)');
    $parser->parse('');
    $parser->parse('((((((1))))))');
}

function usesGenerates()
{
    (new Generates())->run();
}

function usesCopies()
{
    $copies = new Copies();
    $copies->read();
    $copies->copy()->read();
    $copies->copy()->copy()->read();
}

function usesCounter()
{
    $counter = new Counter();
    $counter->step([1, '2.5', 'x']);
    $counter->step(['7']);
}

function usesHeld()
{
    $held = new Held();
    $held->run(3);
    $held->run(4);
}

final class Trail
{
    private $path = [];

    public function step($name = 'start')
    {
        $path = $this->path();
        $path[] = count($path);
        $this->path = $path;
        return $this->last($name);
    }

    public function path()
    {
        return $this->path;
    }

    public function last($name = 'end', $fallback = null)
    {
        $path = $this->path;
        return $path === [] ? 0 : end($path);
    }

    private function __clone()
    {
        $this->path = $this->path();
    }
}

function usesTrail()
{
    $trail = new Trail();
    $trail->step();
    $trail->step('again');
    $trail->path();
    $trail->last();
}
