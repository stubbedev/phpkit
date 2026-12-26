<?php

final class NamedArguments
{
    public string $name = '';

    public static function called(object|string $name): self
    {
        $self = new self();
        $self->name = $name;

        return $self;
    }

    public function taken(): string
    {
        return self::text($this->name);
    }

    private static function text(string $name): string
    {
        return $name;
    }
}

$stringable = new class {
    public function __toString(): string
    {
        return 'kebab-case';
    }
};
$refused = false;
try {
    NamedArguments::called(new stdClass());
} catch (TypeError) {
    $refused = true;
}

return $refused
    && NamedArguments::called($stringable)->name === 'kebab-case'
    && NamedArguments::called($stringable)->taken() === 'kebab-case';
