<?php

declare(strict_types=1);

namespace TaggedCalls;
final class Known {
    public int $size = 1;
    public function take(int $n): int { return $n; }
    public static function make(int $n): int { return $n; }
}
/** @mixin Known */
final class OnlyKnown {}
/** @mixin Known */
class OpenKnown {}
class Forwards extends OpenKnown {
    /** @param array<mixed> $arguments */
    public function __call(string $name, array $arguments): int { return 1; }
    /** @param array<mixed> $arguments */
    public static function __callStatic(string $name, array $arguments): int { return 2; }
    public function __get(string $name): int { return 3; }
}
/**
 * @method int take(int $n)
 * @method static int make(int $n)
 */
final class OnlyTagged {}
/**
 * @method int take(int $n)
 * @method static int make(int $n)
 */
class OpenTagged {
    public function own(): int { return $this->take(1); }
    public static function named(): int { return static::make(1); }
}
/** @method static int make(int $n) */
final class ObjectOnly {
    /** @param array<mixed> $arguments */
    public function __call(string $name, array $arguments): int { return 4; }
    public function within(): int { return self::make(1); }
    public static function without(): int { return self::make(1); }
}
/** @method int take(int $n) */
final class ClassOnly {
    /** @param array<mixed> $arguments */
    public static function __callStatic(string $name, array $arguments): int { return 5; }
}
/** @method int take(int $n) */
interface Taking {}
final class Taken implements Taking {
    public function take(int $n): int { return $n; }
}
/** @method int take(int $n) */
abstract class Asked { public function own(): int { return $this->take(1); } }
final class Answers extends Asked { public function take(int $n): int { return $n; } }

class Declares
{
    public function take(int $n): int { return $n; }
}
/** @method int take(int $n) */
final class Redeclares extends Declares {}
/** @phpstan-require-extends Forwards */
interface Required {}
/** @method int take(int $n) */
interface RequiredTagged extends Required {}
/** @method int take(int $n) */
trait Uses {
    public function own(): int { return $this->take(1); }
}
final class Correct {
    use Uses;
    public function take(int $n): int { return $n; }
    public function declared(Redeclares $r): int { return $r->take(1); }
    public function required(RequiredTagged $r): int { return $r->take(1); }
    public function answered(Answers $a): int { return $a->take(1) + $a->own(); }
    public function known(Known $k): int { return $k->take(1) + Known::make(1) + $k->size; }
    public function mapped(Forwards $f): int { return \count(array_map([$f, 'take'], [1])); }
}
class Outside {
    public function cases(OnlyKnown $a, OpenKnown $b, Forwards $c, OnlyTagged $d, OpenTagged $e, ClassOnly $f, Taking $g, Asked $h, ObjectOnly $i): void
    {
        $a->take(1);
        echo $a->size;
        OnlyKnown::make(1);
        $a->take(...);
        $b->take(1);
        echo $b->size;
        $c->take(1);
        Forwards::make(1);
        echo $c->size;
        $d->take(1);
        OnlyTagged::make(1);
        array_map([$d, 'take'], [1]);
        array_map([$e, 'take'], [1]);
        array_map([$c, 'take'], [1]);
        array_map([OnlyTagged::class, 'make'], [1]);
        $e->take(1);
        OpenTagged::make(1);
        ObjectOnly::make(1);
        $f->take(1);
        $g->take(1);
        $h->take(1);
        if (method_exists($g, 'take')) { $g->take(1); }
        if (method_exists($b, 'take')) { $b->take(1); }
        echo isset($b->size) ? 1 : 0;
        echo $i->within(), $h instanceof Answers ? $h->take(1) : 0;
        (new OpenTagged())->take(1);
    }
}
