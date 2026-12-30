<?php

namespace App\Form;

use Symfony\Component\Form\AbstractType;
use Symfony\Component\Form\DataTransformerInterface;

final class PostType extends AbstractType implements DataTransformerInterface
{
    public function buildForm($builder, array $options): void
    {
    }

    public function transform(mixed $value): mixed
    {
        return $value;
    }

    public function reverseTransform(mixed $value): mixed
    {
        return $value;
    }
}
