<?php

declare(strict_types=1);

final class HandlerOptions
{
    private const KNOWN = [
        'handle_factory' => true,
        'max_host_connections' => true,
        'max_idle_handles' => true,
        'max_total_connections' => true,
        'multiplex' => true,
        'options' => true,
        'select_timeout' => true,
        'transport_sharing' => true,
    ];

    /** @var list<array-key> */
    private array $passed = [];

    public function __construct(array $options)
    {
        foreach ($options as $name => $_) {
            if (!isset(self::KNOWN[$name])) {
                throw new InvalidArgumentException((string) $name);
            }
        }
        $this->keep($options);
    }

    private function keep(array $options): void
    {
        $this->passed = array_keys($options);
    }

    /** @return list<array-key> */
    public static function passed(array $options): array
    {
        return (new self($options))->passed;
    }

    /** @return list<string> */
    public static function known(): array
    {
        return array_keys(self::KNOWN);
    }
}

$refuses = static function (array $options): bool {
    try {
        HandlerOptions::passed($options);
    } catch (InvalidArgumentException) {
        return true;
    }

    return false;
};

return $refuses([1])
    && $refuses([-1 => 1])
    && $refuses(['5' => 1])
    && $refuses(['' => 1])
    && $refuses(['options' => [], 0 => 1])
    && HandlerOptions::passed([]) === []
    && HandlerOptions::passed(array_fill_keys(HandlerOptions::known(), null)) === HandlerOptions::known()
    && array_filter(HandlerOptions::known(), is_string(...)) === HandlerOptions::known();
