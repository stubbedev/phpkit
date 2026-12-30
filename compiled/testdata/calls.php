<?php

namespace App;

use function sprintf;

function byReference(
    array &$items,
    int $count = 1,
): never {
    throw new \LogicException(
        'never'
    );
}

abstract class Calls
{
    private const FORMAT = 'a %s' .
        ' b';

    public function __construct(
        private readonly array $items,
        protected ?self $next = null,
    ) {
    }

    private function own(array &$items, $flags)
    {
        return $this
            ->next
            ?->own(
                $items,
                $flags
            );
    }

    public function arguments($a, $b)
    {
        byReference(
            $a['x'],
            $b
        );
        unknown(
            $a
                ->property,
            $b,
            $this,
            other(
                1
            ),
            ...$a
        );
        $this->own(
            $a,
            $b
        );
        \strlen(
            $a
        );
        return strlen(
            $b
        );
    }

    public static function formats(string $name, $value)
    {
        $text = sprintf(
            self::FORMAT,
            $name
        );
        $text .= sprintf(
            '%d',
            $value
        ) . sprintf(
            '%05d',
            $value
        );
        $known = \in_array(
            $name,
            [
                'a',
                'b',
            ],
            true
        );
        $search = \in_array(
            $name,
            [
                \PHP_EOL,
                $value,
            ]
        );
        return str_replace(
            'a',
            $value ?? static::name(
                $name
            ),
            "$text {$name}
                and $known"
        );
    }

    abstract public static function name(string $name): string;

    public function callbacks(array $list)
    {
        \call_user_func(
            'strlen',
            $list
        );
        \call_user_func_array(
            [$this, 'own'],
            $list
        );
        $all = array_map(
            fn ($item) => $item
                ->id,
            array_filter(
                $list,
                function (
                    $item
                ) use (
                    $list
                ) {
                    return $item;
                }
            )
        );
        return $all
            |> array_values(...)
            |> $this->own(...);
    }

    public function made()
    {
        return [
            new class(
                1
            ) extends Calls {
                public static function name(string $name): string
                {
                    return `ls $name`;
                }
            },
            new \ArrayObject(),
            clone
                $this,
            'key' =>
                $this->items
                    [0],
        ];
    }
}
