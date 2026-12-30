<?php

namespace Symfony\Component\Translation;

class TranslatableMessage
{
    public function __construct(private string $message, private array $parameters = [], private ?string $domain = null) {}
}
