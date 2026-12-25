<?php

use Symfony\Component\Console\Command\Command;
use Symfony\Component\Console\Command\InvokableCommand;

final class AliasedCommand extends Command
{
    public array $read = [];

    public function setAliases(iterable $aliases): static
    {
        $this->read[] = $this->getAliases();

        return parent::setAliases($aliases);
    }
}

$aliases = new \ReflectionProperty(Command::class, 'aliases');
$code = new \ReflectionProperty(Command::class, 'code');
if (!$aliases->isPrivate() || (string) $aliases->getType() !== 'array' || !$aliases->hasDefaultValue() || $aliases->getDefaultValue() !== []) {
    return false;
}
if (!$code->isPrivate() || (string) $code->getType() !== '?' . InvokableCommand::class) {
    return false;
}

$named = new AliasedCommand('one|two|three');
$plain = new Command('a');
$coded = new Command('b');
$coded->setCode(static fn(#[\Symfony\Component\Console\Attribute\Argument] string $name = ''): int => 0);

return $named->read === [[]]
    && $named->getAliases() === ['two', 'three']
    && $plain->getNativeDefinition()->getArguments() === []
    && array_keys($coded->getNativeDefinition()->getArguments()) === ['name'];
