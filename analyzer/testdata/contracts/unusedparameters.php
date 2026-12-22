<?php

namespace UnusedParams;

function idle(int $used, int $unused, int $_ignored): int
{
    return $used;
}

function noop(int $a): void
{
    // nothing
}

function flows(int $a, int $b): int
{
    $c = $a + 1;
    if ($b > 1) {
        return 1;
    }
    $c = $c + 1;
    return 2;
}

function feeds(int $a): void
{
    $dead = $a;
}

function loops(int $a): void
{
    while (rand(0, 1)) {
        $a = $a + 1;
    }
}

function overwritten(int $a): int
{
    $a = 1;
    return $a;
}

function counted(int $a): int
{
    return func_num_args();
}

function dynamic(int $a, string $name): mixed
{
    return $$name;
}

function byRef(int &$a, int &$b): int
{
    $b = 1;
    return 1;
}

function unsets(int $a): int
{
    unset($a);
    return 1;
}

/** @phpstan-assert int $value */
function asserts(mixed $value): void
{
    echo 'x';
}

/** @return ($flag is true ? int : string) */
function conditional(bool $flag): int|string
{
    return 1;
}

function captured(int $a, int $b): \Closure
{
    return function () use ($a) {
        return fn () => 1;
    };
}

function variadic(int $a, int ...$rest): int
{
    return $a;
}

function defaults(int $a = 1, ?int $b = null): int
{
    static $x;
    return 1;
}

interface WithConstructor
{
    public function __construct(int $a);
}

interface Plain
{
}

class Implements_ implements WithConstructor
{
    public function __construct(int $a)
    {
    }
}

class Constructed implements Plain
{
    public function __construct(
        private int $promoted,
        int $empty,
        int $fed
    ) {
        $x = $fed;
    }

    public function open(int $a): int
    {
        return 1;
    }

    private function closed(int $a): int
    {
        return 1;
    }

    private static function closedStatic(int $a): int
    {
        return 1;
    }

    private function __clone()
    {
        $this->closed(1);
        self::closedStatic(1);
        $this->flow(1, 2);
        echo $this->promoted;
    }

    private function flow(int $a, int $b): int
    {
        while (rand(0, 1)) {
            $a++;
        }
        foreach ([1] as $b) {
            echo $b;
        }
        return 1;
    }

    private function nothing(int $a): void
    {
    }
}

class EmptyConstructor
{
    public function __construct(int $a)
    {
    }
}

class Child extends EmptyConstructor
{
    public function __construct(int $a, int $b)
    {
        parent::__construct($a);
    }
}

#[\Attribute]
class Attr
{
    public function __construct(int $a)
    {
    }
}

abstract class Abs
{
    abstract public function __construct(int $a);
}

trait Helps
{
    private function inTrait(int $a): int
    {
        return 1;
    }

    public function calls(): int
    {
        return $this->inTrait(1);
    }
}

class UsesTrait
{
    use Helps;
}

class LoopedConstructor
{
    public function __construct(int $a)
    {
        while (rand(0, 1)) {
            $a++;
        }
    }
}

final class Dead
{
    public function __construct(int $a, int $b)
    {
        if ($a) {
            return;
        }
        throw new \LogicException();
    }
}

function reads(int $a, int &$b): int
{
    return count(func_get_args());
}

function readsOne(int $a): mixed
{
    return func_get_arg(0);
}

function compacts(int $a, int $b): mixed
{
    return compact('a');
}

function catches(int $a, int $b): mixed
{
    try {
        return intdiv(1, $a);
    } catch (\Exception $b) {
        return $b;
    }
}

function branches(int $a, int $b): int
{
    if ($a > 1) {
        $b = 2;
    } else {
        $b = 3;
    }
    return $b;
}

function lists(int $a, array $b): int
{
    [$a] = $b;
    $b['x'] = 1;
    return $a;
}

function writesOffset(array $a): int
{
    $a['x'] = 1;
    return 1;
}

function writesProperty(\stdClass $a): int
{
    $a->x = 1;
    return 1;
}

function defaulted(?int $a): int
{
    $a ??= 1;
    return 1;
}

function references(int $a): int
{
    $x = &$a;
    return 1;
}

function globals(int $a): int
{
    global $a;
    return 1;
}

function arrow(int $a, int $b): \Closure
{
    return fn (int $b) => $a;
}

function inString(int $a, int $b): string
{
    return "x $a {$b}";
}

function nested(int $a): int
{
    function (int $a): int {
        return $a;
    };
    return 1;
}

function dead(int $a): int
{
    return 1;
    echo $a;
}

function throwsOnly(int $a): never
{
    throw new \LogicException('not supported');
}

function gotos(int $a): int
{
    goto end;
    end:
    return 1;
}

function included(int $a): int
{
    include 'x.php';
    return 1;
}

function generator(int $a): iterable
{
    yield 1;
}

function reassigned(string $a): int
{
    $a = trim($a);
    return 1;
}

function never(int $a): int
{
    if (false) {
        echo $a;
    }
    return 1;
}

enum Suits
{
    case A;

    private static function hidden(int $a): int
    {
        return 1;
    }

    public static function show(): int
    {
        return self::hidden(1);
    }
}

$anonymous = new class (1) {
    public function __construct(int $a)
    {
    }
};
