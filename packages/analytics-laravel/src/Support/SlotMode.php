<?php

declare(strict_types=1);

namespace SoftwareCompiler\AnalyticsLaravel\Support;

/**
 * How the `:scc_auth_<n>` predicate tokens are filled.
 *
 *   Noop — every token becomes `1 = 1`, the faithful no-op. This is the fill
 *          the committed value gate and generator use (value_gate_test.go's
 *          valueGateFillSlots, gen_results.py). It is the golden path, never
 *          the runtime path.
 *   Sra   — every token becomes the current subject's row-visibility
 *          predicate, extracted from the SRA authorizer. With no
 *          authorization source the predicate is `0 = 1` (ScopeCompiler's
 *          documented fallback), which denies all rows.
 */
enum SlotMode
{
    case Noop;
    case Sra;
}
