<?php

namespace App\Constants {
    trait Placed
    {
        public const PLACE = __NAMESPACE__;
    }

    interface Rooted
    {
        const ROOT = __NAMESPACE__;
    }

    enum Kind: string
    {
        case Space = __NAMESPACE__;
    }

    final class Space implements Rooted
    {
        use Placed;

        public const NAME = __NAMESPACE__;
        public const CHILD = __NAMESPACE__ . '\\Child';
        public const NESTED = [__NAMESPACE__ => 1, 'in' => __NAMESPACE__];
    }

    const HERE = __NAMESPACE__;

    function spaces(): void
    {
        echo Space::NAME, Space::CHILD, Space::NESTED['in'], Space::PLACE, Space::ROOT, Kind::Space->value, HERE;
        echo \Unplaced::NAME;
    }
}

namespace {
    final class Unplaced
    {
        public const NAME = __NAMESPACE__;
    }
}
