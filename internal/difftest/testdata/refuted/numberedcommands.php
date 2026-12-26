<?php

declare(strict_types=1);

use Symfony\Component\Console\Application;
use Symfony\Component\Console\Command\Command;
use Symfony\Component\Console\CommandLoader\CommandLoaderInterface;
use Symfony\Component\Console\Exception\CommandNotFoundException;

$found = static function (Application $application, string $name): string {
    try {
        return (string) $application->find($name)->getName();
    } catch (CommandNotFoundException $refused) {
        return implode('|', $refused->getAlternatives());
    }
};
$added = static function (string ...$names): Application {
    $application = new Application();
    foreach ($names as $name) {
        $application->addCommand(new Command($name));
    }

    return $application;
};

$numbered = $added('12', '123', '-7', 'cache:clear');
$loaded = $added('7up');
$loaded->setCommandLoader(new class implements CommandLoaderInterface {
    public function get(string $name): Command
    {
        return new Command($name);
    }

    public function has(string $name): bool
    {
        return in_array($name, ['51', '6x'], true);
    }

    public function getNames(): array
    {
        return array_keys(['51' => true, '6x' => true]);
    }
});

return is_int(array_key_first(['12' => true]))
    && $found($numbered, '1') === '12|123'
    && $found($numbered, '-') === '-7'
    && $found($numbered, 'CACHE:C') === 'cache:clear'
    && $found($numbered, '9') === ''
    && $found($loaded, '5') === '51'
    && $found($loaded, '6X') === '6x'
    && $found($loaded, '7') === '7up';
