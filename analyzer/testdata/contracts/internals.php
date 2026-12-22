<?php

namespace Vendor\Lib {
    /** @internal */
    function hidden(): void
    {
        echo 1;
    }

    /** @internal */
    class Hidden
    {
        public const A = 1;
        public int $p = 1;
        public static int $s = 1;

        public function m(): void
        {
            echo 1;
        }

        public static function sm(): void
        {
            echo 1;
        }
    }

    /** @internal */
    interface HiddenInterface
    {
    }

    class Open
    {
        /** @internal */
        public const A = 1;
        /** @internal */
        public int $p = 1;
        /** @internal */
        public static int $s = 1;

        /** @internal */
        public function m(): void
        {
            echo 1;
        }

        /** @internal */
        public static function sm(): void
        {
            echo 1;
        }
    }

    function inside(Hidden $h): void
    {
        hidden();
        echo $h->p;
    }
}

namespace App {
    use Vendor\Lib\Hidden;
    use Vendor\Lib\HiddenInterface;
    use Vendor\Lib\Open;

    function uses(Hidden $h, Open $o): void
    {
        \Vendor\Lib\hidden();
        echo Hidden::A;
        echo $h->p;
        echo Hidden::$s;
        $h->m();
        Hidden::sm();
        echo Open::A;
        echo $o->p;
        echo Open::$s;
        $o->m();
        Open::sm();
        new Hidden();
        echo $o instanceof Hidden;
        echo Hidden::class;
        $f = $o->m(...);
        $g = \Vendor\Lib\hidden(...);
        $o->p = 2;
    }

    class Extending extends Hidden implements HiddenInterface
    {
        public Hidden $x;

        public function call(): void
        {
            $this->m();
            parent::m();
            echo self::A;
        }
    }
}

namespace {
    /** @internal */
    function globalHidden(): void
    {
        echo 1;
    }

    /** @internal */
    class GlobalHidden
    {
        public const A = 1;

        public function m(): void
        {
            echo self::A;
            $this->m();
        }
    }

    globalHidden();
    echo GlobalHidden::A;
    (new GlobalHidden())->m();
    \Vendor\Lib\hidden();
}
