<?php

namespace Internalsymbols\Inner {
    /** @internal */
    class Hidden
    {
        /** @internal */
        public static function encode(): void
        {
        }
    }
    class Pub
    {
        /** @internal */
        public static function encode(): void
        {
        }
        /** @internal */
        public function run(): void
        {
        }
    }
    /** @internal */
    function helper(): void
    {
    }
    interface Limiter
    {
        public function consume(): void;
    }
}

namespace {
    \Internalsymbols\Inner\Hidden::encode();
    \Internalsymbols\Inner\Pub::encode();
    (new \Internalsymbols\Inner\Pub())->run();
    \Internalsymbols\Inner\helper();
}

namespace Internalsymbols\Use2 {
    use Internalsymbols\Inner\Limiter;

    class Fluent
    {
        public static function make(): static
        {
            return new static();
        }
    }

    /** @mixin Fluent */
    class Wrap
    {
    }

    /**
     * @param array<Limiter> $ls
     * @throws \Nowhere\Failed
     */
    function f(array $ls, Fluent $x, Wrap $w, object $o, string $name): void
    {
        foreach ($ls ?: [new \Nowhere\NoLimiter()] as $l) {
            $l->consume();
        }
        $x->make();
        $w->make();
        if ($o instanceof \Nowhere\Routes) {
            echo 1;
        }
        $x->{$name}();
    }

    /** @param array<string, int> $a
     * @param callable(int, int): int $c */
    function g(array $a, callable $c): void
    {
        print_r(array_intersect_uassoc($a, $a, $c));
        print_r(array_diff_uassoc($a, $a, $c));
        print_r(array_diff_ukey($a, $a, $c));
        print_r(array_intersect_ukey($a, $a, $c));
        print_r(array_udiff_uassoc($a, $a, $c, $c));
        print_r(array_uintersect_uassoc($a, $a, $c, $c));
    }
}
