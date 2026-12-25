<?php

use Symfony\Component\Console\Attribute\Ask;
use Symfony\Component\Console\Input\ArrayInput;
use Symfony\Component\Console\Output\NullOutput;
use Symfony\Component\Console\Style\SymfonyStyle;
use Symfony\Component\HttpFoundation\Request;
use Symfony\Component\HttpFoundation\RequestStack;

$formats = new ReflectionProperty(Request::class, 'formats');
(new Request())->setFormat('proof', 'application/x-proof');
(new RequestStack())->resetRequestFormats();

$asked = new class {
    #[Ask('Name?')]
    public string $name = 'given';
};
$bound = Ask::tryFrom(new ReflectionProperty($asked, 'name'), 'name')->getFunction($asked);
$input = new ArrayInput([]);
$bound->invoke(new SymfonyStyle($input, new NullOutput()), $input);

return !isset($formats->getValue()['proof']) && $asked->name === 'given';
