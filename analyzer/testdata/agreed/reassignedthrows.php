<?php
namespace Agreed\Reassignedthrows;

class Reader
{
    /** @param \ReflectionClass<object>|class-string $reflection */
    public function named(\ReflectionClass|string $reflection): ?string
    {
        try {
            $reflection = $reflection instanceof \ReflectionClass ? $reflection : new \ReflectionClass($reflection);
        } catch (\ReflectionException) {
            return null;
        }
        return $reflection->getName();
    }

    /** @param \ReflectionClass<object>|string $reflection */
    public function unsure(\ReflectionClass|string $reflection): ?string
    {
        try {
            $reflection = $reflection instanceof \ReflectionClass ? $reflection : new \ReflectionClass($reflection);
        } catch (\ReflectionException) {
            return null;
        }
        return $reflection->getName();
    }
}
