<?php

namespace ClassRules;

interface Shape
{
    public const string NAME = 'shape';
    protected int $size { get; }
    public int $width { get; }
    public int $height;
}

trait Sized
{
    abstract protected function size(): int;

    private int $limit = 1;

    final public const LIMIT = 10;

    protected const STEP = 1;

    public function grow(): int
    {
        return $this->size() + $this->limit;
    }
}

final class Box
{
    use Sized;

    public const LIMIT = 11;

    public const STEP = 1;

    protected function size(): int
    {
        return 1;
    }
}

abstract class Base
{
    public readonly string $label;
    public int $count = 0;
    protected ?string $note = null;
    public static int $made = 0;
    /** @var list<int> */
    public array $items = [];
    public self|null $next = null;

    /** @var int */
    public const CODE = 1;
    protected const LEVEL = 'a';

    public function __construct()
    {
        $this->label = 'base';
    }

    /** @final */
    public function id(): int
    {
        return 1;
    }

    abstract public function area(): int;
}

class Square extends Base
{
    public string $label = 'square';
    public int|string $count = 0;
    public ?string $note = null;
    public int $made = 0;
    public array $items = [];
    public self|null $next = null;

    public const CODE = 2;
    public const LEVEL = 'b';

    public function id(): int
    {
        return 2;
    }

    public function area(): int
    {
        return 4;
    }
}

abstract class Partial
{
    public function missing(): void;

    abstract private function hidden(): void;

    final private function sealed(): void
    {
    }

    public function __construct(private int $a, private int ...$rest)
    {
    }
}

class Concrete
{
    abstract public function left(): void;

    public function empty(): void;

    public function __construct(): void
    {
    }

    public function set(public int $a): void
    {
    }
}

enum Suit: string implements \Serializable
{
    case Hearts = 'h';
    case Spades = 's';
    case Clubs = 'h';
    case Stars = 'h';
    case Diamonds;

    public const Wild = 'w';
    public const Hearts = 'x';

    public function __toString(): string
    {
        return '';
    }

    public static function from(string $value): self
    {
        return self::Hearts;
    }

    public static function tryFrom(string $value): self
    {
        return self::Hearts;
    }

    public function __invoke(): void
    {
    }

    public function serialize()
    {
        return '';
    }

    public function unserialize(string $data)
    {
    }
}

enum Plain
{
    case A = 1;
    case B;

    public static function from(string $value): self
    {
        return self::B;
    }

    public function __clone()
    {
    }
}

/** @consistent-constructor */
class Consistent
{
    private function __construct()
    {
    }

    public static function make(): self
    {
        return new self();
    }
}

class Money
{
    public private(set) int $amount = 1;
    public protected(set) int $cents = 1;
    public callable $format;
    public ?callable $other;
    final protected int $sealed = 1;
    /** @readonly */
    public int $frozen = 1;
    /** @var int */
    public const string UNIT = 'x';
    public const float RATE = 1;
    public const ?int NONE = null;
    /** @var non-empty-string */
    public const EMPTY = '';
}

class Coin extends Money
{
    public int $amount = 2;
    public private(set) int $cents = 2;
    protected int $sealed = 2;
}

final readonly class Point
{
    public $x;
    public static int $y;
    public int $z = 1;

    public function __construct(public int $a)
    {
    }

    public int $a;
}

/** @immutable */
class Frozen
{
    public int $value = 1;
}

class Hooked
{
    public int $virtual = 1 { get => 1; }
    public int $backed = 1 { get => $this->backed; }
    public int $setter = 1 { set => $value; }
    public readonly int $locked { get => 1; }
    private int $final { final get => 1; }
    public string $name { get => ''; set(string $v) { } }
}

class Rehooked extends Hooked
{
    public string $name;
    public int|string $virtual { get => 1; }
}
