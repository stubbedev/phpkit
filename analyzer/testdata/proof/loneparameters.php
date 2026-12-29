<?php

declare(strict_types=1);

namespace LoneParameters;

final class Ends
{
    public function __construct(private \Closure $then)
    {
    }

    public function __destruct()
    {
        ($this->then)();
    }
}

final class Alone
{
    /** @param array<string, Ends|int> $given */
    public function local(array $given): bool
    {
        $options = $given;

        return $this->filledAlone($options) && $this->filledAlone($given);
    }

    public function made(Ends $ends): bool
    {
        $options = ['x' => $ends, 'a' => 1];
        unset($ends);
        ksort($options);

        return self::handedOn($options);
    }

    /** @param array<string, Ends|int> $options */
    private static function handedOn(array &$options): bool
    {
        $options['y'] = 1;

        return is_array($options) && self::filledStatically(options: $options);
    }

    /** @param array<string, Ends|int> $options */
    private static function filledStatically(array &$options): bool
    {
        if (isset($options['x'])) {
            unset($options['x']);
        }

        return is_array($options);
    }

    /** @param array<string, Ends|int> $options */
    private function filledAlone(array &$options): bool
    {
        if (isset($options['x'])) {
            unset($options['x']);
        }

        return is_array($options);
    }
}

final class Properties
{
    /** @var mixed */
    public $options = [];

    public function property(): bool
    {
        return $this->filled($this->options);
    }

    /** @param array<string, Ends|int> $options */
    private function filled(array &$options): bool
    {
        if (isset($options['x'])) {
            unset($options['x']);
        }

        return is_array($options);
    }
}

final class Referred
{
    /** @var mixed */
    public $options = [];

    public function referred(): bool
    {
        $options = &$this->options;

        return $this->filled($options);
    }

    /** @param array<string, Ends|int> $options */
    private function filled(array &$options): bool
    {
        if (isset($options['x'])) {
            unset($options['x']);
        }

        return is_array($options);
    }
}

final class Left
{
    /** @var mixed */
    public $options = [];

    public function left(Ends $ends): bool
    {
        $options = ['x' => $ends];
        unset($ends);
        $this->keep($options);

        return $this->filled($options);
    }

    /** @param array<string, Ends|int> $options */
    private function keep(array &$options): void
    {
        $this->options = &$options;
    }

    /** @param array<string, Ends|int> $options */
    private function filled(array &$options): bool
    {
        if (isset($options['x'])) {
            unset($options['x']);
        }

        return is_array($options);
    }
}

final class Paired
{
    /** @var mixed */
    public $options = [];

    public function paired(): mixed
    {
        return call_user_func_array([$this, 'filled'], [&$this->options]);
    }

    /** @param array<string, Ends|int> $options */
    private function filled(array &$options): bool
    {
        if (isset($options['x'])) {
            unset($options['x']);
        }

        return is_array($options);
    }
}

final class FirstClass
{
    /** @var mixed */
    public $options = [];

    public function made(): \Closure
    {
        return $this->filled(...);
    }

    /** @param array<string, Ends|int> $options */
    private function filled(array &$options): bool
    {
        if (isset($options['x'])) {
            unset($options['x']);
        }

        return is_array($options);
    }
}

final class Texts
{
    /** @var mixed */
    public $options = [];

    public function text(): mixed
    {
        return call_user_func_array('self::filled', [&$this->options]);
    }

    /** @param array<string, Ends|int> $options */
    private static function filled(array &$options): bool
    {
        if (isset($options['x'])) {
            unset($options['x']);
        }

        return is_array($options);
    }
}

final class Magic
{
    /** @var mixed */
    public $options = [];

    public function __call(string $name, array $arguments): mixed
    {
        return $this->$name($this->options);
    }

    /** @param array<string, Ends|int> $options */
    private function filled(array &$options): bool
    {
        if (isset($options['x'])) {
            unset($options['x']);
        }

        return is_array($options);
    }
}

final class Bound
{
    /** @var mixed */
    public $options = [];

    /** @param array<string, Ends|int> $options */
    private function filledByBound(array &$options): bool
    {
        if (isset($options['x'])) {
            unset($options['x']);
        }

        return is_array($options);
    }
}

function bound(Bound $bound): mixed
{
    $filled = \Closure::bind(static fn (Bound $of): bool => $of->filledByBound($of->options), null, Bound::class);

    return $filled($bound);
}

final class Captured
{
    public mixed $then = null;

    public function captured(Ends $ends): bool
    {
        $options = ['x' => $ends];
        unset($ends);
        $this->then = function () use (&$options): void {
            $options = null;
        };

        return $this->filled($options);
    }

    /** @param array<string, Ends|int> $options */
    private function filled(array &$options): bool
    {
        if (isset($options['x'])) {
            unset($options['x']);
        }

        return is_array($options);
    }
}

final class Defined
{
    /** @var array<string, mixed> */
    private array $kept = [];

    public function given(): bool
    {
        $ends = new Ends(function (): void {
            $this->kept['options'] = null;
        });
        $options = ['x' => $ends];
        unset($ends);

        return $this->filled($options);
    }

    /** @param array<string, Ends|int> $options */
    private function filled(array &$options): bool
    {
        $this->kept = get_defined_vars();
        if (isset($options['x'])) {
            unset($options['x']);
        }

        return is_array($options);
    }
}
