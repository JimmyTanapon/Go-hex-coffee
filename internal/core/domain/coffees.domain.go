package domain

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Coffee struct {
	ID                        primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	Name                      string             `json:"name" bson:"name"`
	ScientificName            string             `json:"scientific_name" bson:"scientific_name"`
	Origin                    string             `json:"origin" bson:"origin"`
	CaffeineContentMgPer100ml int                `json:"caffeine_content_mg_per_100ml" bson:"caffeine_content_mg_per_100ml"`
	RoastRecommendation       string             `json:"roast_recommendation" bson:"roast_recommendation"`
	FlavorProfile             []string           `json:"flavor_profile" bson:"flavor_profile"`
	AromaNotes                []string           `json:"aroma_notes" bson:"aroma_notes"`
	AltitudeMeters            int                `json:"altitude_meters" bson:"altitude_meters"`
	Description               string             `json:"description" bson:"description"`
}
