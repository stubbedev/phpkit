<?php

namespace Undeclared\PassedOn;

final class Circle
{
    public $radius = 1;
}

function identity($v)
{
    return $v;
}

function wrap($v)
{
    return [$v];
}

function either($v, $w = 'nobody')
{
    return $v ?: $w;
}

function swapped($a, $b)
{
    return ['first' => $b, 'second' => $a];
}

function nested($v, $n)
{
    return $n ? nested([$v], $n - 1) : $v;
}

function alternating($a, $b, $n)
{
    return $n ? alternating($b, $a, $n - 1) : $a;
}

function yields($v)
{
    yield $v;
}

function later($v)
{
    return function () use ($v) {
        return $v;
    };
}

function guarded($v)
{
    if (!is_object($v)) {
        throw new \InvalidArgumentException();
    }

    return $v;
}

function called($v)
{
    return is_callable($v) ? $v : null;
}

function withoutNull($v)
{
    return $v === null ? 0 : $v;
}

function padded($v)
{
    $v = str_pad($v, 3);

    return $v;
}

function searched($v)
{
    if (strpos($v, 'x') === false) {
        return $v;
    }

    return '';
}

function increased($v)
{
    $w = $v;
    $w++;

    return $w;
}

function filled($v)
{
    $w = $v;
    $w['k'] = 'words';

    return $w;
}

function emptied($v)
{
    $w = $v;
    unset($w['a']);

    return $w;
}

function sorted($v)
{
    $w = $v;
    sort($w);

    return $w;
}

function eachWritten($v)
{
    $w = $v;
    foreach ($w as &$item) {
        $item = 'words';
    }

    return $w;
}

function throughAlias($v)
{
    $w = &$v;
    $w = 'words';

    return $v;
}

function throughCapture($v)
{
    $write = function () use (&$v) {
        $v = 'words';
    };
    $write();

    return $v;
}

function throughName($v)
{
    $name = 'v';
    $$name = 'words';

    return $v;
}

function throughExtract($v)
{
    extract(['v' => 'words']);

    return $v;
}

function replacedByCallee($v)
{
    replaces($v);

    return $v;
}

function replaces(&$target)
{
    $target = 'words';
}

function byReference(&$v)
{
    $v = 'words';

    return $v;
}

function gathered(...$all)
{
    return $all;
}

function everyArgument($v)
{
    return func_get_args();
}

function compacted($v)
{
    return compact('v');
}

function merged($v)
{
    return array_merge($v, ['words']);
}

function typed(string $v)
{
    return $v;
}

class Overridden
{
    public function same($v)
    {
        return $v;
    }

    final public function always($v)
    {
        return $v;
    }

    public static function pair($v)
    {
        return [$v, $v];
    }
}

final class Overrides extends Overridden
{
    public function same($v)
    {
        return "$v";
    }
}

function passes()
{
    $circle = identity(new Circle());
    $wrapped = wrap(3);
    $wrappedTwice = wrap(wrap('a'));
    $chosen = either(null, 1.5);
    $default = either(null);
    $named = swapped(b: 1, a: 'words');
    $unpacked = swapped(...[1, 'words']);
    $deep = nested(1, 2);
    $turned = alternating(1, 'words', 3);
    $yielded = yields(1);
    $first = $yielded->current();
    $kept = later(new Circle())();
    $object = guarded(new Circle());
    $function = called('strlen');
    $method = called([new Overrides(), 'always']);
    $some = withoutNull('a');
}

function changes()
{
    $padded = padded(7);
    $searched = searched(7);
    $increased = increased('z');
    $filled = filled([1]);
    $emptied = emptied(['a' => 1]);
    $sorted = sorted(['b' => 1]);
    $written = eachWritten([1]);
    $aliased = throughAlias(1);
    $captured = throughCapture(1);
    $named = throughName(1);
    $extracted = throughExtract(1);
    $replaced = replacedByCallee(1);
    $one = 1;
    $referred = byReference($one);
    $gathered = gathered(1, 'words');
    $arguments = everyArgument(1);
    $compacted = compacted(1);
    $merged = merged([1]);
    $typed = typed('a');
}

function sharedItems()
{
    $one = 1;
    $list = [&$one];
    $same = identity($list);
    $one = 'words';
    $item = $same[0];
}

function castObject()
{
    $object = (object) ['a' => 1];
    $same = identity($object);
    $object->a = 'words';
    $read = $same->a;
}

function onMethods()
{
    $overridden = (new Overrides())->same(1);
    $always = (new Overrides())->always(1);
    $pair = Overridden::pair(1.5);
}
