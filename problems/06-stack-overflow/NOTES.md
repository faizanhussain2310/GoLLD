Functional Requirements: 
- Users can post questions, answer questions, and comment on questions and answers.
- Users can vote on questions and answers.
- Questions should have tags associated with them.
- Users can search for questions based on keywords, tags, or user profiles.
- The system should assign reputation score to users based on their activity and the quality of their contributions.
- The system should handle concurrent access and ensure data consistency.


Phase 1: 
Clarifications: 
- Should tags be predefined or user-defined? // assuming dynamic
- Are there any scope for strategy to handle reputation scoring? // assuming strategy
- Assuming we can add tags dynamically to questions only while creating them.
- Not taking the case of having replies to answers.

Phase 2: 
Entities: 
- User(Name, EmailID, ReputationScore, List<Question>, List<Answer>, List<Tag>)
- Question(ID, Title, Body, List<Tag>, List<Answer>, List<Comment>, VoteCount)
- Answer(ID, body, VoteCount, List<Comment>)
- Comment(ID, Body)
- Tag()
- TagManager

Phase 3: 
Relationships:
- User --has a -- Question
- User --has a -- Answer
- User --has a -- Comment
- Question --has a -- Tag
- Question --has a -- Answer
- Answer --has a -- Comment

Phase 4: 
Core Data Structures:
- Using maps for efficient lookups and storage.

Phase 5: 
Public API: 
type User interface {
  PostQuestion()
  PostAnswer()
  PostComment()
  ReputationScore() int
}
