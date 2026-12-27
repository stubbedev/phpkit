<?php

namespace Reflecting;

final class Missing extends \RuntimeException
{
}

final class Reader
{
    /** @throws Missing */
    private function find(string $name): string
    {
        return $name === '' ? throw new Missing('none') : $name;
    }

    public function nullable(\ReflectionParameter $p): bool
    {
        try {
            if (($type = $p->getType()) instanceof \ReflectionNamedType) {
                $this->find($type->getName());
            }
        } catch (Missing $e) {
            return $p->getType()->allowsNull();
        }

        return true;
    }
}
