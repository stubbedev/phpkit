<?php

declare(strict_types=1);

use Symfony\Component\Console\Attribute\Argument;
use Symfony\Component\Console\Attribute\Ask;

final class CommandWithArguments
{
    public function __invoke(
        #[Argument] string $userName,
        #[Argument(name: 'given')] string $other,
        #[Argument, Ask('Which file?')] string $filePath,
    ): void {}
}

$arguments = array_map(Argument::tryFrom(...), (new ReflectionMethod(CommandWithArguments::class, '__invoke'))->getParameters());
$names = array_map(static fn (Argument $argument): mixed => (new ReflectionProperty(Argument::class, 'name'))->getValue($argument), $arguments);

return $names === ['user-name', 'given', 'file-path'];
