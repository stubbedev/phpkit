<?php

use Symfony\Component\Console\Attribute\Argument;
use Symfony\Component\Console\Attribute\Ask;
use Symfony\Component\Console\Attribute\Interact;
use Symfony\Component\Console\Attribute\MapInput;
use Symfony\Component\Console\Command\Command;
use Symfony\Component\Console\Command\InvokableCommand;
use Symfony\Component\Console\Interaction\Interaction;

final class AskedAddress
{
    #[Argument, Ask('Street?')]
    public string $street;

    #[Argument, Ask('City?')]
    public string $city;

    #[Interact]
    public function confirm(): void {}
}

final class AskedCustomer
{
    #[Argument, Ask('Name?')]
    public string $name;

    #[MapInput]
    public AskedAddress $address;

    #[Interact]
    public function confirm(): void {}
}

$run = static fn(#[Argument, Ask('Before?')] string $before, #[MapInput] AskedCustomer $customer, #[MapInput] AskedAddress $address): int => 0;
$command = new InvokableCommand(new Command('asks'), $run);
$interactions = \Closure::bind(function (): ?array {
    $this->collectInteractions();

    return $this->interactions;
}, $command, InvokableCommand::class)();

$input = MapInput::tryFrom((new \ReflectionFunction($run))->getParameters()[1]);
$keys = 0;
foreach ([$input->getPropertyInteractions(), $input->getMethodInteractions()] as $given) {
    if (!$given instanceof \Generator) {
        return false;
    }
    foreach ($given as $key => $_) {
        if (!is_int($key)) {
            return false;
        }
        ++$keys;
    }
}

return $keys === 5
    && (new \ReflectionClass(MapInput::class))->isFinal()
    && count($interactions) === 9
    && array_is_list($interactions)
    && array_all($interactions, static fn(mixed $interaction): bool => $interaction instanceof Interaction);
