<?php

namespace Undeclared\Properties;

class Node
{
    private $name;
    private $children = [];
    private $parent;
    private $size = 0;
    private $open = false;
    private static $made = 0;
    private static $byName = [];

    public function __construct(string $name)
    {
        $this->name = $name;
        self::$made++;
        self::$byName[$name] = $this;
    }

    public function add(Node $child)
    {
        $child->parent = $this;
        $this->children[] = $child;
        $this->size += 1 + $child->size;
        $this->open = !$this->open;
        return $this;
    }

    public function read()
    {
        $name = $this->name;
        $children = $this->children;
        $parent = $this->parent;
        $size = $this->size;
        $open = $this->open;
        $made = self::$made;
        $byName = self::$byName;
        return $size;
    }
}

final class Nested
{
    private $rows = [];
    private $counts = ['a' => 1, 'b' => 2];
    private $text = '';
    private $label = 'x';

    public function fill(string $key, int $value)
    {
        $this->rows[$key]['value'] = $value;
        $this->rows[$key]['twice'][] = $value * 2;
        unset($this->counts['a']);
        $this->counts['c'] = 1.5;
        $this->text .= $key;
        $this->label[0] = 'y';
        [$this->label] = [$key];
    }

    public function read()
    {
        $rows = $this->rows;
        $counts = $this->counts;
        $text = $this->text;
        $label = $this->label;
    }
}

final class Written
{
    private $sorted = ['b' => 2, 'a' => 1];
    private $matches;
    private $referred = 1;
    private $looped = [1];
    private $item = [1];
    private $lent = 1;
    private $removed = 1;
    private $captured = 1;
    private $never;
    private $swapped = 1;
    private $dead = 1;

    public function change(array &$out)
    {
        sort($this->sorted);
        preg_match('/a/', 'a', $this->matches);
        $referred = &$this->referred;
        $referred = 'x';
        foreach ($this->looped as &$one) {
            $one = 'x';
        }
        unset($one);
        $items = [&$this->item];
        $items[0] = 'x';
        $this->lend($this->lent);
        unset($this->removed);
        $change = function () {
            $this->captured = 'x';
        };
        $change();
        [$this->swapped, $other] = ['x', 1];
        return;
        $this->dead = 'x';
    }

    private function lend(&$value)
    {
        $value = 'x';
    }

    public function read()
    {
        $sorted = $this->sorted;
        $matches = $this->matches;
        $referred = $this->referred;
        $looped = $this->looped;
        $item = $this->item;
        $lent = $this->lent;
        $removed = $this->removed ?? null;
        $captured = $this->captured;
        $never = $this->never;
        $swapped = $this->swapped;
        $dead = $this->dead;
    }
}

final class Named
{
    private $one = 1;
    private $two = 2;

    public function set(string $name)
    {
        $this->$name = 'x';
    }

    public function read()
    {
        $one = $this->one;
        $two = $this->two;
    }
}

final class Moved
{
    private $moved = 1;
    private $kept = 1;

    public function read()
    {
        $moved = $this->moved;
        $kept = $this->kept;
    }
}

function move(Moved $object)
{
    (function () {
        $this->moved = 'x';
    })->call($object);
}

trait Counts
{
    private $count = 0;

    public function count()
    {
        $count = $this->count;
        return $count;
    }
}

final class CountsWords
{
    use Counts;

    public function add(string $words)
    {
        $this->count = $words;
    }
}

final class CountsNumbers
{
    use Counts;

    public function add()
    {
        $this->count++;
        $counted = $this->count();
    }
}

class Parented
{
    private $own = 1;

    public function own()
    {
        $own = $this->own;
        return $own;
    }

    public function give(Parented $other)
    {
        $other->own = 'given';
    }
}

class Child extends Parented
{
    public $own = 2.5;
}

final class Overflowing
{
    private $n = PHP_INT_MAX;

    public function next()
    {
        $n = ++$this->n;
        $m = $this->n + 1;
        return $m;
    }
}

final class Growing
{
    private $grown = [];

    public function grow()
    {
        $this->grown = ['in' => $this->grown];
        $grown = $this->grown;
    }
}

final class Included
{
    private $included = 1;

    public function load(string $file)
    {
        include $file;
        $included = $this->included;
    }
}

final class Lazy
{
    private $cache;

    public function get()
    {
        if ($this->cache === null) {
            $this->cache = $this->make();
        }
        $cache = $this->cache;
        return $cache;
    }

    private function make()
    {
        return ['a' => 1];
    }
}

function usesNode()
{
    $node = new Node('a');
    $node->add((new Node('b'))->add(new Node('5')))->add(new Node('c'));
    $node->read();
}

function usesNested()
{
    $nested = new Nested();
    $nested->read();
    $nested->fill('a', 1);
    $nested->read();
    $nested->fill('5', 2);
    $nested->read();
}

function usesWritten()
{
    $written = new Written();
    $written->read();
    $out = [];
    $written->change($out);
    $written->read();
}

function usesNamed()
{
    $named = new Named();
    $named->set('one');
    $named->read();
}

function usesMoved()
{
    $moved = new Moved();
    move($moved);
    $moved->read();
}

function usesCounts()
{
    $words = new CountsWords();
    $words->count();
    $words->add('a');
    $words->count();
    $numbers = new CountsNumbers();
    $numbers->add();
    $numbers->add();
}

function usesParented()
{
    $child = new Child();
    $child->own();
    (new Parented())->give($child);
    $child->own();
}

function usesOverflowing()
{
    $overflowing = new Overflowing();
    $overflowing->next();
}

function usesGrowing()
{
    $growing = new Growing();
    for ($i = 0; $i < 12; $i++) {
        $growing->grow();
    }
}

function usesLazy()
{
    $lazy = new Lazy();
    $lazy->get();
    $lazy->get();
}

final class Defaults
{
    private static $count = 1;
    private $counts = static function () {
        return self::$count;
    };

    public function count()
    {
        self::$count = 'many';
        $counted = ($this->counts)();
        return $counted;
    }
}
