<?php
namespace Agreed\Inheritedconstructors;

class Failure extends \Exception {}

/** Has a constructor of its own. */
class Documented extends \Exception
{
    /** @param string $message
     *  @param int $code */
    public function __construct($message = '', $code = 0) { parent::__construct($message, $code); }
}

final class Direct extends \Exception
{
    public function __construct($message = '', $code = 0, ?\Throwable $previous = null)
    {
        parent::__construct($message, $code, $previous);
    }
}

final class Between extends Failure
{
    public function __construct(public readonly string $type, $message = '', $code = 0, ?\Throwable $previous = null)
    {
        parent::__construct($message, $code, $previous);
    }
}

final class Below extends Documented
{
    public function __construct($message = '', $code = 0)
    {
        parent::__construct($message, $code);
    }
}

final class Typed extends Failure
{
    public function __construct(string $message = '', int $code = 0) { parent::__construct($message, $code); }
}

function make(): void
{
    throw new Between('t', 'm', 1);
}

/** @param class-string<\UnitEnum> $name */
function reflected(object $any, \UnitEnum $case, string $name): void
{
    echo (new \ReflectionEnum($any))->getName();
    echo (new \ReflectionEnum($case))->getName();
    echo (new \ReflectionEnum($name))->getName();
}
