package social

import (
	"fmt"
	"sync"
	"tbo_backend/clients"
	"tbo_backend/objects"
	"tbo_backend/utils"
)

func GetFollowedStories(currentUserId string, uploadType string) ([]objects.StoryFeedResponse, error) {

	defer utils.HandlePanic()

	// --- STEP 1: Get Friend IDs from Follow Table ---
	var friendIds []string
	followQuery := fmt.Sprintf("SELECT friend_id FROM %s WHERE user_id = ?", objects.FollowCollection)
	iter := clients.ScyllaSession.Query(followQuery, currentUserId).Iter()

	var fId string
	for iter.Scan(&fId) {
		friendIds = append(friendIds, fId)
	}
	if err := iter.Close(); err != nil {
		return nil, err
	}

	if len(friendIds) == 0 {
		return []objects.StoryFeedResponse{}, nil
	}

	// --- STEP 2: Fetch User Info and Stories ---
	// We use a map to group data by UserID
	feedMap := make(map[string]*objects.StoryFeedResponse)
	var mu sync.Mutex
	var wg sync.WaitGroup

	for _, id := range friendIds {
		wg.Add(1)
		go func(fId string, uploadType string) {
			defer wg.Done()

			// A. Fetch Friend Profile Details
			var name, dp string
			userQuery := fmt.Sprintf("SELECT name, profile_photo FROM %s WHERE user_id = ?", objects.UsersCollection)
			_ = clients.ScyllaSession.Query(userQuery, fId).Scan(&name, &dp)

			// B. Fetch Recent Stories (last 24h ideally, but here fetching all for post_type='story')
			storyQuery := fmt.Sprintf("SELECT media, posts_type FROM %s WHERE user_id = ? AND upload_type = ?", objects.PostsCollection)
			sIter := clients.ScyllaSession.Query(storyQuery, fId, uploadType).Iter()

			var posts []objects.PostsElement
			var media, pType string
			for sIter.Scan(&media, &pType) {
				posts = append(posts, objects.PostsElement{Media: media, PostType: pType})
			}
			_ = sIter.Close()

			// C. Only add to feed if they actually have stories
			if len(posts) > 0 {
				mu.Lock()
				feedMap[fId] = &objects.StoryFeedResponse{
					UserID: fId,
					Name:   name,
					DP:     dp,
					Posts:  posts,
				}
				mu.Unlock()
			}
		}(id, uploadType)
	}
	wg.Wait()

	// --- STEP 3: Convert Map to Slice ---
	var finalFeed []objects.StoryFeedResponse
	for _, item := range feedMap {
		finalFeed = append(finalFeed, *item)
	}

	return finalFeed, nil
}
