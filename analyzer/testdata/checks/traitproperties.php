<?php

namespace Checks\TraitProperties;

const FIVE = 5;

trait Settings
{
    public int $limit = 5;
    public $loose;
    protected ?string $name = null;
    public static array $all = [];
    public readonly int $id;
    public int $hooked {
        get => 1;
    }
}

final class Same
{
    use Settings;

    public int $limit = FIVE;
    public $loose = null;
    protected null|string $name = null;
    public static array $all = [];
    public readonly int $id;
}

final class Different
{
    use Settings;

    public int $limit = 6;
    public $loose = 1;
    protected ?string $name;
    public array $all = [];
    public int $id;
    public int $hooked;
}

final class Retyped
{
    use Settings;

    public int|string $limit = 5;
    public ?int $loose = null;
    public ?string $name = null;
}

trait Others
{
    public int $limit = 7;
    public $free = 1;
}

final class Both
{
    use Settings;
    use Others;
}

trait Nested
{
    use Others;
}

final class ThroughNested
{
    use Others, Nested;

    public $free = 1.0;
}

class Base
{
    public $loose = 5;
    public int $limit = 9;
}

final class Inherits extends Base
{
    use Settings;
}

trait Typed
{
    public int $p;
}

trait Valued
{
    public int $p = 5;
}

trait Untyped
{
    public $p;
}

final class Promotes
{
    use Typed;

    public function __construct(public int $p = 5) {}
}

final class PromotesUntyped
{
    use Untyped;

    public function __construct(public $p = 5) {}
}

final class PromotesSameValue
{
    use Valued;

    public function __construct(public int $p = 5) {}
}

final class PromotesOtherType
{
    use Typed;

    public function __construct(public string $p = 'a') {}
}

final class PromotesHidden
{
    use Typed;

    public function __construct(protected int $p = 5) {}
}

final class PromotesTyped
{
    use Untyped;

    public function __construct(public int $p = 5) {}
}

final class PromotesReadonly
{
    use Typed;

    public function __construct(public readonly int $p = 5) {}
}

final class Declares
{
    use Typed;

    public int $p = 5;
}

trait Promoting
{
    public function __construct(public int $p = 5) {}
}

final class UsesPromoting
{
    use Promoting;

    public int $p;
}

final class UsesPromotingWithValue
{
    use Promoting;

    public int $p = 5;
}

final class UsesBoth
{
    use Typed, Promoting;
}

final class OtherValue
{
    use Valued;

    public int $p = 6;
}
