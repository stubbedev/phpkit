<?php

namespace Symfony\Component\Translation;

function t(string $message, array $parameters = [], ?string $domain = null): TranslatableMessage
{
    return new TranslatableMessage($message, $parameters, $domain);
}
