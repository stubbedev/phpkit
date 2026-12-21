<?php

namespace E;

enum Kind: string
{
    case Plain = 'p';
    case Fancy = Base::PREFIX . 'f';
}

class Base
{
    public const PREFIX = 'c';
}

class Derived
{
    public const JOINED = Base::PREFIX . 'y';
    public const CHAINED = self::JOINED . 'z';
    public const NAMED = Kind::Plain->name;
    public const VALUED = Kind::Fancy->value;
    public const UNKNOWN = Missing::X . 'y';

    /** @return self::JOINED */
    public function joined() {}

    /** @return self::CHAINED */
    public function chained() {}

    /** @return self::NAMED */
    public function named() {}

    /** @return self::VALUED */
    public function valued() {}

    /** @return self::UNKNOWN */
    public function unknown() {}
}
