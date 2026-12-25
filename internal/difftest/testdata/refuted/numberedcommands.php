<?php

declare(strict_types=1);

final class NumberedCommands
{
    /** @var array<array-key, true> */
    private array $commands = [];

    public function add(string ...$names): void
    {
        foreach ($names as $name) {
            $this->commands[$name] = true;
        }
    }

    /** @return list<array-key> */
    public function names(): array
    {
        return array_keys($this->commands);
    }

    /** @return array<int, array-key>|false */
    public function matching(string $name, string $modifiers): array|false
    {
        return preg_grep('{^'.preg_quote($name).'[^:]*}'.$modifiers, $this->names());
    }
}

$commands = new NumberedCommands();
$commands->add('12', '-7', 'cache:clear', '123', 'Cache:warm');

return $commands->names() === [12, -7, 'cache:clear', 123, 'Cache:warm']
    && $commands->matching('12', '') === [0 => 12, 3 => 123]
    && $commands->matching('-', '') === [1 => -7]
    && $commands->matching('cache', '') === [2 => 'cache:clear']
    && $commands->matching('cache', 'i') === [2 => 'cache:clear', 4 => 'Cache:warm']
    && $commands->matching('x', 'i') === [];
