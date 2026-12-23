<?php

namespace MagicDocs;

class Base
{
    public $size = 1;
    protected $hidden = 'h';

    public function label()
    {
        return 'l';
    }

    public function typed(): int
    {
        return 1;
    }

    /** @return list<int> */
    public function listed(): array
    {
        return [1];
    }

    private function secret()
    {
        return 1;
    }
}

/**
 * @property int $size
 * @method string label()
 * @method string typed()
 * @method Kid listed()
 */
class Kid extends Base
{
}

class Grandkid extends Kid
{
}

function documented(Kid $kid, Grandkid $grandkid, Base $base): void
{
    $size = $kid->size;
    $label = $kid->label();
    $native = $kid->typed();
    $inherited = $grandkid->size;
    $method = $grandkid->label();
    $listed = $kid->listed();
    $undocumented = $base->size;
}

/** @param callable(): array{int, string} $pair */
function stacked(callable $pair): string
{
    /** @var int $x */
    /** @var string $y */
    [$x, $y] = $pair();
    $first = $x;
    $second = $y;
    return $first . $second;
}

/**
 * @param non-empty-array<string, int> $map
 * @param non-empty-list<int> $list
 */
function slices(array $map, array $list, int $n): void
{
    $head = array_slice($map, 0, 20);
    $start = array_slice($list, 0, 20);
    $later = array_slice($list, 1, 20);
    $some = array_slice($list, 0, $n);
}

enum Suit: string
{
    case Hearts = 'h';
    case Spades = 's';

    public static function all(): void
    {
        $own = self::cases();
        $late = static::cases();
        $from = self::from('h');
    }
}

trait Documented
{
    /** @return int */
    public function replaced()
    {
        return 1;
    }

    /** @return non-empty-string */
    abstract public function demanded();

    /** @return int */
    public function brought()
    {
        return 1;
    }
}

class Replacing
{
    use Documented;

    public function replaced()
    {
        return 'a';
    }

    public function demanded()
    {
        return 'd';
    }
}

function replacing(Replacing $r): void
{
    $replaced = $r->replaced();
    $demanded = $r->demanded();
    $brought = $r->brought();
}
