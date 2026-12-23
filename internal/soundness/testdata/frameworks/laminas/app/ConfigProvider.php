<?php

namespace App;

use Laminas\ServiceManager\Factory\InvokableFactory;

final class ConfigProvider
{
    /** @return array<string, mixed> */
    public function __invoke(): array
    {
        return ['dependencies' => ['factories' => [Mailer::class => InvokableFactory::class], 'invokables' => ['report' => Report::class]]];
    }
}
