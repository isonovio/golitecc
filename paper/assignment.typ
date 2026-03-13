#let assignment(
    title: "Assignment Title",
    authors: (),
    date: datetime.today(),
    details: (:),
    body,
) = {
    let course = if "course_code" in details and "course_name" in details {
        details.course_code + " " + details.course_name
    } else if "course_code" in details {
        details.course_code
    } else if "course_name" in details {
        details.course_name
    } else { none }

    let subtitle = if course != none and "session" in details {
        course + " - " + details.session
    } else if course != none {
        course
    } else if "session" in details {
        details.session
    } else { none }

    set page(
        paper: "us-letter",
        margin: (x: 1.2cm, y: 1.8cm),
        header: context [
            #set align(bottom + right)
            #set text(.8em)
            #set par(spacing: .5em)
            #if counter(page).get().at(0) > 1 [
                #if subtitle != none { subtitle }

                #title
            ]
        ],
        footer: context [
            #set align(top + center)
            #counter(page).display("1/1", both: true)
        ],
        columns: 2,
    )

    set par(
        justify: true,
        leading: 0.5em,
    )

    set text(
        font: "Vollkorn",
        size: 10pt,
    )
    show smallcaps: set text(font: "Vollkorn SC")

    set heading(
        numbering: "1.a.i",
    )
    show heading.where(
        level: 1,
    ): it => block(width: 100%)[
        #set align(center)
        #set text(
            size: 1em,
            weight: "bold",
            fill: eastern,
        )
        #smallcaps(it)
    ]
    show heading.where(
        level: 2,
    ): it => text(
        size: 1em,
        weight: "bold",
        fill: blue,
    )[
        #it
    ]
    show heading.where(
        level: 3,
    ): it => text(
        size: 1em,
        weight: "bold",
        style: "italic",
        fill: olive,
    )[
        #it
    ]

    show link: underline

    place(
        top + center,
        float: true,
        scope: "parent",
        clearance: 2em,
    )[
        #text(1.5em, title)

        #authors.join(", ")

        #date.display()
    ]
    body
}
