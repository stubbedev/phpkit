<?php

namespace Symfony\UX\TwigComponent\Attribute;

#[\Attribute(\Attribute::TARGET_CLASS)]
class AsTwigComponent
{
    public function __construct(private ?string $name = null, private string|FromMethod|null $template = null, private bool $exposePublicProps = true, private string $attributesVar = 'attributes') {}
}
