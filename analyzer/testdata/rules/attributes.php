<?php

namespace AttributeRules;

#[\Attribute(\Attribute::TARGET_METHOD | \Attribute::TARGET_PARAMETER)]
class OnMethod
{
}

#[\Attribute(\Attribute::TARGET_CLASS | \Attribute::IS_REPEATABLE)]
class Many
{
    public function __construct(public int $n = 0)
    {
    }
}

#[\Attribute(flags: \Attribute::TARGET_PROPERTY)]
class OnProperty
{
}

#[\Attribute]
class Anywhere
{
}

class Not
{
}

#[Many(1), Many(2)]
#[OnMethod]
#[Not]
#[ANYWHERE]
class Used
{
    #[OnMethod]
    public int $a = 1;

    #[OnProperty, OnProperty]
    public int $b = 1;

    #[OnProperty, \ReturnTypeWillChange]
    public const C = 1;

    #[OnMethod(1)]
    #[Anywhere, Anywhere]
    #[\Override]
    #[\NoDiscard]
    public function run(#[OnMethod] int $a, #[OnProperty] int $b, #[\SensitiveParameter] int $c): int
    {
        return $a + $b + $c;
    }

    public function __construct(#[OnProperty] public int $p, #[OnMethod] private int $q, #[Many] int $r)
    {
        echo $this->q + $r;
    }
}

#[OnMethod, Anywhere, \Deprecated, \AllowDynamicProperties]
function free(#[Anywhere] int $a): int
{
    $f = #[OnMethod] fn (#[OnProperty] int $x) => $x;
    $g = #[OnProperty] static function (int $x): int { return $x; };
    $h = new #[OnMethod] class {
        #[OnMethod] public int $z = 1;
    };

    return $a + $f(1) + $g(2) + $h->z;
}

#[\AllowDynamicProperties]
enum Kind
{
    #[OnMethod]
    case A;
}

#[\AllowDynamicProperties]
readonly class Fixed
{
}

#[\AllowDynamicProperties]
class Loose
{
}

#[\Deprecated]
enum Old
{
}
