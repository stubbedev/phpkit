<?php
namespace Added;

class Kinds
{
    public const KIND = 'macro';

    public function labels(): array
    {
        return ['mixin' => 'Mixin', 'macro' => 'Macro'];
    }
}
