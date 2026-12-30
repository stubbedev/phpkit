<?php

declare(strict_types=1);

namespace App;

use App\Money\Price as Cost;
use App\Dollars\Price;
use Doctrine\ORM\Mapping as ORM;

/**
 * An order that somebody placed.
 *
 * @template T
 */
final class Order extends Base implements Countable
{
    use Logs;

    const LIMIT = 20, FLOOR = 1;

    public const NEW_NAME = 'a value of its own';

    /** @var list<Item> */
    private array $lines = [];

    private int $count = 0,
        $size = 2;

    /** @ORM\Column(type="text") */
    private string $label;

    public string $name {
        get => $this->label;
        set => rtrim($value);
    }

    public function __construct(private readonly Cost $price, protected ?int $taxes)
    {
        $this->label = 'x';
    }

    /**
     * What all of it costs.
     *
     * @param  int  $times
     *     how often that is
     */
    public function total(int $times): int
    {
        $sum = $this->price->times($times);
        return $sum + self::LIMIT; // all of it
    }

    public function formatted(): string
    {
        return sprintf(
            '%d',
            array_sum([
                1,
                2,
                3,
            ]),
        );
    }

    public function commented(): Cost
    {
        /** @var Cost $price */
        $price = $this->price;
        return $price;
    }

    public function typed()
    {
        /** @var Cost|null $price */
        $price = make();
        return $price;
    }

    /** @return list<string> */
    public function documented(): array
    {
        return [];
    }

    /**
     * @param int $a
     * @return string
     */
    public function repeated(int $a): string
    {
        return "$a";
    }

    public function newName(): string
    {
        return $this->label . 'something of its own';
    }

    public function imported(): Price
    {
        return new Price();
    }

    public function sameImport(): \App\Money\Price
    {
        return new Cost;
    }

    public function anonymous(): object
    {
        return new class {
            const INNER = 1;
            public function run(): int
            {
                return 2;
            }
        };
    }

    public function added(): void
    {
    }
}

function helper(array $a, $b = NULL)
{
    return array_filter($a, fn ($x) => $x >= $b);
}

const DEFAULTS = ['a' => 1];
define('App\VERSION', '1.1');
