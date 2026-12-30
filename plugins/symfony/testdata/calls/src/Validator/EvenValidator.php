<?php

namespace App\Validator;

use Symfony\Component\Validator\Constraint;
use Symfony\Component\Validator\ConstraintValidatorInterface;

final class EvenValidator implements ConstraintValidatorInterface
{
    public function validate(mixed $value, Constraint $constraint): void
    {
    }
}
