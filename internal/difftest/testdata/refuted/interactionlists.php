<?php

use Symfony\Component\Console\Attribute\Argument;
use Symfony\Component\Console\Attribute\Ask;
use Symfony\Component\Console\Attribute\Interact;
use Symfony\Component\Console\Attribute\MapInput;
use Symfony\Component\Console\Command\Command;
use Symfony\Component\Console\Command\InvokableCommand;
use Symfony\Component\Console\Interaction\Interaction;

final class AskedInput
{
    #[Argument]
    #[Ask('one?')]
    public string $one;

    #[Argument]
    #[Ask('two?')]
    public string $two;

    #[MapInput]
    public AskedNested $nested;

    #[Interact]
    public function first(): void {}

    #[Interact]
    public function second(): void {}
}

final class AskedNested
{
    #[Argument]
    #[Ask('three?')]
    public string $three;

    #[Interact]
    public function third(): void {}
}

final class AskingCommand
{
    public function __invoke(#[Argument] #[Ask('zero?')] string $zero, #[MapInput] AskedInput $input, #[Argument] #[Ask('last?')] string $last): int
    {
        return 0;
    }

    #[Interact]
    public function own(): void {}
}

$command = new InvokableCommand(new Command('a'), new AskingCommand());
$held = new \ReflectionProperty(InvokableCommand::class, 'interactions');
if (!$command->isInteractive() || !$held->isPrivate() || !(new \ReflectionClass(MapInput::class))->isFinal()) {
    return false;
}
$interactions = $held->getValue($command);

return array_is_list($interactions)
    && count($interactions) === 9
    && array_filter($interactions, static fn(mixed $interaction): bool => !$interaction instanceof Interaction) === [];
