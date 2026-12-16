import React from "react"
import { render } from "@testing-library/react"
import { FiderContext } from "@fider/services"
import { fiderMock } from "@fider/services/testing"
import { Post } from "@fider/models"
import { ListPosts } from "./ListPosts"

const post = (number: number) =>
  ({
    id: number + 100,
    number,
    slug: `idea-${number}`,
    title: `Idea ${number}`,
    description: "",
    status: "open",
    tags: [],
    votesCount: 1,
    commentsCount: 0,
    isApproved: true,
  }) as unknown as Post

describe("<ListPosts />", () => {
  test("cards show the idea's own number, not its position in the list", () => {
    const { container } = render(
      <FiderContext.Provider value={fiderMock.notAuthenticated()}>
        <ListPosts posts={[post(57), post(47)]} tags={[]} emptyText="" />
      </FiderContext.Provider>
    )
    expect(Array.from(container.querySelectorAll(".c-post__number")).map((x) => x.textContent)).toEqual(["#57", "#47"])
  })
})
