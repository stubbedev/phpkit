<?php

namespace Undeclared\Parameters;

final class Called
{
    public function run(string $text, $anything)
    {
        $this->twice(1);
        $this->twice('a', $text);
        $this->optional();
        $this->optional(2);
        $this->named(second: 1, first: 'x');
        $this->spread(...[1, 2]);
        $this->anything($anything);
        $this->deep([1, 2, [3, [4, []]]]);
        $this->counted(0);
        $this->referring($text);
        $this->variadic(1, 'a');
        self::fixed(1.5);
        static::late(1);
        $list = ['b', 'a'];
        usort($list, [$this, 'compare']);
        $this->compare(1, 2);
        $first = $this->first(...);
        $this->first(1);
        $name = 'dyn' . 'amic';
        $this->onlyNull(null);
        $closure = fn($x) => $this->inside($x, 1);
        $this->thrown(1);
    }

    private function twice($value, $other = null)
    {
        $value = $value;
        $other = $other;
    }

    private function optional($value = 'none')
    {
        $value = $value;
        return $value;
    }

    private function named($first, $second)
    {
        $first = $first;
        $second = $second;
    }

    private function spread($first, $second)
    {
        $first = $first;
    }

    private function anything($value)
    {
        $value = $value;
    }

    private function deep($list)
    {
        foreach ($list as $item) {
            if (is_array($item)) {
                $this->deep($item);
            }
        }
        $list = $list;
    }

    private function counted($depth)
    {
        $depth = $depth;
        if ($depth < 3) {
            $this->counted($depth + 1);
        }
        return $depth;
    }

    private function referring(&$value)
    {
        $value = $value;
        $value = 1;
    }

    private function variadic(...$values)
    {
        $values = $values;
    }

    private static function fixed($value)
    {
        $value = $value;
    }

    private static function late($value)
    {
        $value = $value;
    }

    private function compare($a, $b)
    {
        $a = $a;
        return 0;
    }

    private function first($value)
    {
        $value = $value;
    }

    private function onlyNull($value)
    {
        $value = $value;
    }

    private function inside($x, $y)
    {
        $x = $x;
        $y = $y;
    }

    private function uncalled($value)
    {
        $value = $value;
        $this->calledByUncalled(1);
    }

    private function calledByUncalled($value)
    {
        $value = $value;
    }

    private function thrown($value)
    {
        $value = $value;
        throw new \LogicException();
    }
}

class Others
{
    public function on(Others $other, $unknown, Called $called)
    {
        $other->given(1);
        $unknown->maybe(1);
        $called->elsewhere(1);
        $this->maybe('a');
        $this->elsewhere('a');
    }

    private function given($value)
    {
        $value = $value;
    }

    private function maybe($value)
    {
        $value = $value;
    }

    private function elsewhere($value)
    {
        $value = $value;
    }
}

class Dynamic
{
    public function run(string $method)
    {
        $this->$method('x');
        $this->known(1);
    }

    private function known($value)
    {
        $value = $value;
    }
}

trait Shares
{
    public function share()
    {
        $this->shared(1);
    }

    private function shared($value)
    {
        $value = $value;
        return [$value];
    }
}

final class Sharing
{
    use Shares;

    public function more()
    {
        $shared = $this->shared('x');
    }
}

final class Tree
{
    private $left;
    private $value;

    public function insert(int $value)
    {
        $this->left = $this->grow($this->left, $value);
    }

    private function grow($node, $value)
    {
        if ($node === null) {
            $node = new self();
            $node->value = $value;
            return $node;
        }
        $node->left = $node->grow($node->left, $value);
        return $node;
    }

    public function read()
    {
        $left = $this->left;
        $value = $this->value;
    }
}

function usesCalled()
{
    (new Called())->run('a', 1.5);
}

function usesOthers()
{
    $others = new Others();
    $others->on(new Others(), new Others(), new Called());
}

function usesSharing()
{
    $sharing = new Sharing();
    $sharing->share();
    $sharing->more();
}

function usesTree()
{
    $tree = new Tree();
    $tree->insert(1);
    $tree->insert(2);
    $tree->read();
}
