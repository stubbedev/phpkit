<?php
namespace Agreed\Missingparts;
interface Named { public function label(): string; }
abstract class Type {}
final class Plain {}
final class Field { public string $name = 'f'; public ?string $description = null; }
final class Consumer
{
    public static function take(string $name): string { return $name; }

    /** @param Type&Named $type */
    public function one($type): string { return self::take($type->name); }

    /** @param (Type&Named)|Field $object */
    public function some(object $object): string { return self::take($object->name); }

    /** @param Field|(Type&Named) $object */
    public function turned(object $object): string { return self::take($object->name); }

    /** @param Field|Plain $object */
    public function plain(object $object): string { return self::take($object->name); }

    /** @param Field|Named $object */
    public function abst(object $object): string { return self::take($object->name); }

    /** @param Field|Plain $object */
    public function kept(object $object): string { $n = $object->name; return self::take($n); }
}

/** @param (Type&Named)|Field $object */
function described(object $object): string
{
    $description = $object->description;
    if ($description === null) { return ''; }
    \Agreed\shown($description);
    return strpos($description, "\n") === false ? "\n" . $description : $description;
}

/** @param (Type&Named)|Field $object */
function wrong(object $object): int
{
    return $object->name;
}

/** @param (Type&Named)|Field|null $object */
function maybe(?object $object): string
{
    return $object === null ? '' : $object->name;
}

/** @param (Type&Named)|Field $object */
function guarded(object $object): string
{
    return $object instanceof Field ? $object->name : $object->label();
}

/** @param (Type&Named)|Field $object */
function called(object $object): string
{
    return $object->label();
}
