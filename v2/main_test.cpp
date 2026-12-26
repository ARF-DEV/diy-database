#include <gtest/gtest.h>

TEST(HelloTest, BasicAssertion) {
  EXPECT_STRNE("hello", "world");
  EXPECT_EQ(1, 1);
}
