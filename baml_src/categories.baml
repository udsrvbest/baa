enum Category {
    @@dynamic
}

function Categorize(input: string) -> Category {
    client "anthropic/claude-3-5-sonnet-20241022"
    prompt #"
        Classify it
        {{ input }}

        {{ ctx.output_format }}
    "#
}
