<?php

trait Labelled
{
    public function label(?string $given): string
    {
        $prefix = self::PREFIX;
        $value = $this->value;
        if ($this instanceof LabelledCount) {
            $extra = 1;
            return $prefix . $this->describe();
        }
        if ($given === null) {
            return $this->describe();
        }

        return $prefix . $given . $value;
    }
}

final class LabelledCount
{
    use Labelled;

    private const PREFIX = 'count';
    private int $value = 1;

    private function describe(): string
    {
        return 'n' . $this->value;
    }
}

final class LabelledName
{
    use Labelled;

    private const PREFIX = 'name';
    private string $value = '';

    /** @return non-empty-string */
    private function describe(): string
    {
        return 'name' . $this->value;
    }
}
