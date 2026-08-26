package model

import (
	"github.com/google/uuid"
	"sync"
)

type SceneRegistry struct {
	mu     sync.RWMutex
	scenes map[uuid.UUID]Scene
	active uuid.UUID
}

func NewSceneRegistry() *SceneRegistry { return &SceneRegistry{scenes: make(map[uuid.UUID]Scene)} }

func (r *SceneRegistry) Add(scene Scene) error {
	if len(scene.Cues) == 0 {
		return ErrEmptyScene{}
	}
	for _, cue := range scene.Cues {
		if err := ValidateCue(cue); err != nil {
			return err
		}
	}
	r.mu.Lock()
	r.scenes[scene.ID] = scene
	r.active = scene.ID
	r.mu.Unlock()
	return nil
}

func (r *SceneRegistry) Get(id uuid.UUID) (Scene, bool) {
	r.mu.RLock()
	scene, ok := r.scenes[id]
	r.mu.RUnlock()
	return scene, ok
}

func (r *SceneRegistry) Active() (Scene, bool) {
	r.mu.RLock()
	id := r.active
	scene, ok := r.scenes[id]
	r.mu.RUnlock()
	return scene, ok
}

func (r *SceneRegistry) UpdateGeneration(id uuid.UUID, generation int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	scene, ok := r.scenes[id]
	if !ok {
		return ErrSceneNotFound{id}
	}
	scene.Generation = generation
	for i := range scene.Cues {
		scene.Cues[i].Generation = generation
	}
	r.scenes[id] = scene
	return nil
}

type ErrEmptyScene struct{}

func (ErrEmptyScene) Error() string { return "scene has no cues" }

type ErrSceneNotFound struct{ ID uuid.UUID }

func (e ErrSceneNotFound) Error() string { return "scene not found: " + e.ID.String() }
