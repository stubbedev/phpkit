<?php

declare(strict_types=1);

namespace App;

use App\Money\Price;
use Doctrine\ORM\Mapping as ORM;

/**
 * An order.
 *
 * @template T
 */
final class Order extends Base implements Countable
{
    use Logs;

    const LIMIT = 10, FLOOR = 1;

    public const OLD_NAME = 'a value of its own';

    /** @var list<Line> */
    private array $lines = [];

    private int $count = 0, $size = 1;

    /** @ORM\Column(type="string") */
    private string $label;

    public string $name {
        get => $this->label;
        set => trim($value);
    }

    public function __construct(private readonly Price $price, protected int $taxes)
    {
        $this->label = 'x';
    }

    /**
     * What it costs.
     *
     * @param int $times how often
     */
    public function total(int $times): int
    {
        // add it all up
        $sum = $this->price->times($times);

        return $sum + self::LIMIT;
    }

    public function formatted(): string
    {
        return sprintf('%d', array_sum([1, 2, 3]));
    }

    public function commented(): Price
    {
        /** @var Price $price */
        $price = $this->price;
        return $price;
    }

    public function typed()
    {
        /** @var Price $price */
        $price = make();
        return $price;
    }

    /** @return list<int> */
    public function documented(): array
    {
        return [];
    }

    public function repeated(int $a): string
    {
        return "$a";
    }

    public function oldName(): string
    {
        return $this->label . 'something of its own';
    }

    public function imported(): Price
    {
        return new Price();
    }

    public function sameImport(): Price
    {
        return new Price();
    }

    /** @see Order::total() */
    public function dropped(): void
    {
    }

    public function anonymous(): object
    {
        return new class {
            const INNER = 1;
            public function run(): int
            {
                return 1;
            }
        };
    }

    public function moved(): int
    {
        return $this->count * 17;
    }
}

function helper(array $a, $b = null)
{
    return array_filter($a, fn ($x) => $x > $b);
}

const DEFAULTS = ['a' => 1];
define('App\VERSION', '1.0');
