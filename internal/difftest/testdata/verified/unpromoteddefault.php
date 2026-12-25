<?php

abstract class PromotedLoader
{
    public function __construct(protected ?string $env = null)
    {
    }
}

final class TaggedLoader extends PromotedLoader
{
    /** @param list<class-string> $tagged */
    public function __construct(private array $tagged = [])
    {
    }

    public function env(): string
    {
        return $this->env ?? implode(',', $this->tagged);
    }
}

return !(new ReflectionProperty(PromotedLoader::class, 'env'))->isInitialized(new TaggedLoader());
