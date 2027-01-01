<?php

namespace SettersFar;

trait Even
{
    public function step0(): static
    {
        return $this;
    }

    public function step2(): static
    {
        return $this->step1();
    }

    public function step4(): static
    {
        return $this->step3();
    }

    public function step6(): static
    {
        return $this->step5();
    }

    public function step8(): static
    {
        return $this->step7();
    }

    public function step10(): static
    {
        return $this->step9();
    }

    public function step12(): static
    {
        return $this->step11();
    }

    public function step14(): static
    {
        return $this->step13();
    }

    public function step16(): static
    {
        return $this->step15();
    }

    public function step18(): static
    {
        return $this->step17();
    }

    public function step20(): static
    {
        return $this->step19();
    }

    public function there(): static
    {
        return $this->here();
    }
}

final class Context
{
    use Even;

    public int $limit = 0;

    public function setLimit(int $limit): static
    {
        $this->limit = $limit;

        return $this;
    }

    public function step1(): static
    {
        return $this->step0();
    }

    public function step3(): static
    {
        return $this->step2();
    }

    public function step5(): static
    {
        return $this->step4();
    }

    public function step7(): static
    {
        return $this->step6();
    }

    public function step9(): static
    {
        return $this->step8();
    }

    public function step11(): static
    {
        return $this->step10();
    }

    public function step13(): static
    {
        return $this->step12();
    }

    public function step15(): static
    {
        return $this->step14();
    }

    public function step17(): static
    {
        return $this->step16();
    }

    public function step19(): static
    {
        return $this->step18();
    }

    public function here(): static
    {
        return $this->there();
    }
}

function far(Context $ctx): void
{
    $ctx->step20()->setLimit(3);
    $ctx->limit;
}

function circular(Context $ctx): void
{
    $ctx->here()->setLimit(3);
    $ctx->limit;
}
